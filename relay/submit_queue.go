package relay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	submitQueueBatch      = 200
	submitQueueBurst      = 64
	submitRetryBackoffSec = 5
)

// RunSubmitQueue 每秒把本地排队里最早的任务提交给上游。
func RunSubmitQueue() {
	tick := 0
	for {
		time.Sleep(time.Second)
		tick++
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					common.SysError(fmt.Sprintf("submit queue panic: %v", recovered))
				}
			}()
			dispatchSubmitQueue()
		}()
		if tick%60 == 0 {
			service.ReconcileSubmitOccupancy(context.Background())
		}
	}
}

func dispatchSubmitQueue() {
	tasks := model.ListAwaitingSubmitTasks(submitQueueBatch)
	if len(tasks) == 0 {
		return
	}
	groups := make(map[string][]*model.Task)
	order := make([]string, 0)
	for _, task := range tasks {
		if task == nil {
			continue
		}
		key := fmt.Sprintf("%d\x00%s", task.ChannelId, taskOriginModel(task))
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], task)
	}
	for _, key := range order {
		dispatchSubmitGroup(groups[key])
	}
}

func dispatchSubmitGroup(tasks []*model.Task) {
	sent := 0
	for _, listed := range tasks {
		if sent >= submitQueueBurst {
			return
		}
		if listed == nil {
			continue
		}
		if listed.PrivateData.NextSubmitAt > time.Now().Unix() {
			return
		}
		if !service.TryDispatchLock(listed.TaskID) {
			return
		}
		stop := dispatchOneQueuedTask(listed.TaskID)
		service.UnlockDispatch(listed.TaskID)
		if stop {
			return
		}
		sent++
	}
}

// dispatchOneQueuedTask 处理一条排队任务。名额仍不够时返回 true，让同组后面的任务继续等。
func dispatchOneQueuedTask(taskID string) bool {
	ctx := context.Background()
	task, exist, err := model.GetByOnlyTaskId(taskID)
	if err != nil || !exist || task == nil || !task.AwaitingSubmit() || task.Status != model.TaskStatusQueued {
		return false
	}
	modelName := taskOriginModel(task)
	ch, err := model.GetChannelById(task.ChannelId, true)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			failAwaitingTask(ctx, task, "渠道不存在")
			return false
		}
		postponeAwaitingTask(task)
		return true
	}
	if ch.Status != common.ChannelStatusEnabled {
		failAwaitingTask(ctx, task, "渠道已禁用")
		return false
	}
	limit, configured := ch.GetSetting().FindSubmitLimit(modelName)
	waitMinutes := dto.DefaultSubmitWaitMin
	if configured {
		waitMinutes = limit.WaitMinutes
	}
	if task.SubmitTime > 0 && time.Now().Unix()-task.SubmitTime >= int64(waitMinutes)*60 {
		failAwaitingTask(ctx, task, fmt.Sprintf("排队超过%d分钟仍未提交", waitMinutes))
		return false
	}

	c, info, setupErr := replayTaskContext(task, ch, modelName)
	if setupErr != nil {
		failAwaitingTask(ctx, task, setupErr.Error())
		return false
	}
	adaptor := GetTaskAdaptor(task.Platform)
	if adaptor == nil {
		failAwaitingTask(ctx, task, "无法提交该任务")
		return false
	}
	adaptor.Init(info)
	if taskErr := prepareQueuedAdaptor(c, info, adaptor, task.Platform); taskErr != nil {
		if retryableSubmitError(taskErr) {
			postponeAwaitingTask(task)
			return true
		}
		failAwaitingTask(ctx, task, taskErr.Message)
		return false
	}

	var held *service.HeldSlot
	if configured {
		var deferSubmit bool
		held, deferSubmit = service.AcquireSubmitSlot(ch.Id, modelName, task.TaskID, ch.GetSetting())
		if deferSubmit {
			return true
		}
	}

	if bgAdaptor, ok := adaptor.(channel.BackgroundTaskAdaptor); ok && bgAdaptor.IsBackgroundSubmit(info.UpstreamModelName) {
		if req, reqErr := relaycommon.GetTaskRequest(c); reqErr == nil {
			info.BackgroundTaskReq = &req
		}
		if !markQueuedTaskSubmitted(ctx, task, "", nil, info, held) {
			if held != nil {
				held.Finish(true, true)
			}
			return false
		}
		if held != nil {
			held.Finish(true, false)
		}
		go RunBackgroundTask(task, bgAdaptor, info)
		return false
	}

	sent := false
	upstream, taskErr := executeTaskUpstream(c, info, adaptor, &sent)
	if held != nil {
		held.Finish(sent, taskErr != nil)
	}
	if taskErr != nil {
		if retryableSubmitError(taskErr) {
			postponeAwaitingTask(task)
			return true
		}
		message := taskErr.Message
		if message == "" && taskErr.Error != nil {
			message = taskErr.Error.Error()
		}
		failAwaitingTask(ctx, task, message)
		return false
	}
	markQueuedTaskSubmitted(ctx, task, upstream.UpstreamTaskID, upstream.TaskData, info, held)
	return false
}

func prepareQueuedAdaptor(c *gin.Context, info *relaycommon.RelayInfo, adaptor channel.TaskAdaptor, platform constant.TaskPlatform) *dto.TaskError {
	if info.RelayMode == relayconstant.RelayModeImageTaskSubmit {
		if taskErr := relaycommon.ValidateImageTaskRequest(c, info); taskErr != nil {
			return taskErr
		}
	}
	if info.RelayMode == relayconstant.RelayMode3DTaskSubmit {
		if taskErr := relaycommon.Validate3DTaskRequest(c, info); taskErr != nil {
			return taskErr
		}
	}
	if taskErr := adaptor.ValidateRequestAndSetAction(c, info); taskErr != nil {
		return taskErr
	}
	modelName := info.OriginModelName
	if modelName == "" {
		modelName = service.CoverTaskActionToModelName(platform, info.Action)
	}
	info.OriginModelName = modelName
	info.UpstreamModelName = modelName
	if err := helper.ModelMappedHelper(c, info, nil); err != nil {
		return service.TaskErrorWrapperLocal(err, "model_mapping_failed", http.StatusBadRequest)
	}
	return nil
}

func replayTaskContext(task *model.Task, channel *model.Channel, modelName string) (*gin.Context, *relaycommon.RelayInfo, error) {
	if len(bytes.TrimSpace(task.UserRequest)) == 0 {
		return nil, nil, errors.New("缺少可重放的请求")
	}
	path := task.PrivateData.RequestPath
	if path == "" {
		path = "/v1/video/generations"
	}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(task.UserRequest))
	req.Header.Set("Content-Type", "application/json")
	c, _ := gin.CreateTestContext(recorder)
	c.Request = req
	if err := middleware.SetupContextForSelectedChannel(c, channel, modelName); err != nil {
		return nil, nil, err
	}
	c.Set("id", task.UserId)
	c.Set("relay_mode", task.PrivateData.RelayMode)
	c.Set("platform", string(task.Platform))
	common.SetContextKey(c, constant.ContextKeyUsingGroup, task.Group)
	common.SetContextKey(c, constant.ContextKeyUserGroup, task.Group)

	info, err := relaycommon.GenRelayInfo(c, types.RelayFormatTask, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	info.InitChannelMeta(c)
	if info.TaskRelayInfo == nil {
		info.TaskRelayInfo = &relaycommon.TaskRelayInfo{}
	}
	info.PublicTaskID = task.TaskID
	info.Action = task.Action
	info.OriginModelName = modelName
	info.UpstreamModelName = modelName
	info.UserId = task.UserId
	info.UsingGroup = task.Group
	info.TokenId = task.PrivateData.TokenId
	info.RelayMode = task.PrivateData.RelayMode
	if bc := task.PrivateData.BillingContext; bc != nil {
		info.PriceData.Quota = task.Quota
		info.PriceData.ModelPrice = bc.ModelPrice
		info.PriceData.ModelRatio = bc.ModelRatio
		info.PriceData.OtherRatios = bc.OtherRatios
		info.PriceData.GroupRatioInfo.GroupRatio = bc.GroupRatio
		info.BilledDurationSec = bc.BilledDurationSec
	}
	return c, info, nil
}

func markQueuedTaskSubmitted(ctx context.Context, task *model.Task, upstreamTaskID string, taskData []byte, info *relaycommon.RelayInfo, held *service.HeldSlot) bool {
	oldStatus := task.Status
	task.Status = model.TaskStatusNotStart
	task.Progress = "0%"
	task.AwaitingUpstream = false
	task.PrivateData.AwaitingUpstream = false
	task.PrivateData.NextSubmitAt = 0
	task.PrivateData.SubmitSlotHeld = held != nil && held.Occupancy
	if upstreamTaskID != "" {
		task.PrivateData.UpstreamTaskID = upstreamTaskID
	}
	if len(taskData) > 0 {
		task.Data = taskData
	}
	if info != nil {
		if len(info.UpstreamRequestBody) > 0 {
			task.UpstreamRequest = service.SanitizeRequestLog(info.UpstreamRequestBody)
		}
		if len(info.UpstreamResponseBody) > 0 {
			task.UpstreamResponse = service.SanitizeRequestLog(info.UpstreamResponseBody)
		}
		if info.PriceData.Quota > 0 && info.PriceData.Quota != task.Quota {
			service.RecalculateTaskQuota(ctx, task, info.PriceData.Quota, "提交后计费调整")
		}
	}
	won, err := task.UpdateWithStatus(oldStatus)
	if err != nil {
		logger.LogError(ctx, fmt.Sprintf("update queued task %s: %v", task.TaskID, err))
		return false
	}
	if !won {
		logger.LogInfo(ctx, fmt.Sprintf("queued task %s already moved", task.TaskID))
		return false
	}
	return true
}

func failAwaitingTask(ctx context.Context, task *model.Task, reason string) {
	oldStatus := task.Status
	now := time.Now().Unix()
	task.Status = model.TaskStatusFailure
	task.Progress = "100%"
	task.FinishTime = now
	task.FailReason = reason
	task.AwaitingUpstream = false
	task.PrivateData.AwaitingUpstream = false
	won, err := task.UpdateWithStatus(oldStatus)
	if err != nil || !won {
		return
	}
	service.ReleaseTaskSubmitSlot(task)
	if task.Quota != 0 {
		service.RefundTaskQuota(ctx, task, reason)
	}
}

func postponeAwaitingTask(task *model.Task) {
	task.PrivateData.NextSubmitAt = time.Now().Unix() + submitRetryBackoffSec
	_, _ = task.UpdateWithStatus(model.TaskStatusQueued)
}

func retryableSubmitError(taskErr *dto.TaskError) bool {
	if taskErr == nil {
		return false
	}
	if taskErr.StatusCode == http.StatusTooManyRequests || taskErr.StatusCode == http.StatusRequestTimeout {
		return true
	}
	return taskErr.StatusCode >= 500
}

func taskOriginModel(task *model.Task) string {
	if task == nil {
		return ""
	}
	if task.Properties.OriginModelName != "" {
		return task.Properties.OriginModelName
	}
	if task.PrivateData.BillingContext != nil {
		return task.PrivateData.BillingContext.OriginModelName
	}
	return ""
}
