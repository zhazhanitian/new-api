package service

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
)

const submitOccupancyPrefix = "submit_occ:"

var submitLimitNow = func() time.Time { return time.Now() }

// HeldSlot 是一次已经占到的提交名额。
// 占用量在任务失败时释放，成功则一直持有到任务结束。
// 时间窗在决定发出请求时计数，请求没发出去才退回。
type HeldSlot struct {
	Occupancy bool
	Window    bool
	ChannelID int
	Model     string
	TaskID    string
	windowKey string
}

// Finish 在这次提交尝试结束时调用。sent 表示已经向上游发出请求。
func (h *HeldSlot) Finish(sent bool, failed bool) {
	if h == nil {
		return
	}
	if h.Window && !sent {
		undoWindow(h.windowKey)
	}
	if h.Occupancy && failed {
		ReleaseSubmitOccupancy(h.ChannelID, h.Model, h.TaskID)
	}
}

// AcquireSubmitSlot 按渠道和模型尝试占名额。
// 没有配置时直接放行。名额不够时 deferSubmit 为真，调用方应本地排队。
// 计数失败时也改为排队，避免把上游并发打穿。
func AcquireSubmitSlot(channelID int, modelName, taskID string, settings dto.ChannelSettings) (*HeldSlot, bool) {
	limit, ok := settings.FindSubmitLimit(modelName)
	if !ok || channelID <= 0 || taskID == "" {
		return nil, false
	}
	held := &HeldSlot{
		ChannelID: channelID,
		Model:     limit.Model,
		TaskID:    taskID,
		Occupancy: limit.Mode == dto.SubmitLimitOccupancy,
		Window:    limit.Mode == dto.SubmitLimitWindow,
	}
	var acquired bool
	var err error
	if held.Occupancy {
		acquired, err = acquireOccupancy(channelID, limit.Model, taskID, limit.Limit)
	} else {
		held.windowKey, acquired, err = acquireWindow(channelID, limit.Model, limit.Limit, limit.WindowSec)
	}
	if err != nil {
		logger.LogError(context.Background(), fmt.Sprintf("submit limit acquire failed channel=%d model=%s: %v", channelID, limit.Model, err))
		return nil, true
	}
	if !acquired {
		return nil, true
	}
	return held, false
}

// ReleaseSubmitOccupancy 释放占用量名额。时间窗不在这里释放。
func ReleaseSubmitOccupancy(channelID int, modelName, taskID string) {
	if channelID <= 0 || taskID == "" || modelName == "" {
		return
	}
	key := occupancyKey(channelID, modelName)
	if redisReady() {
		if err := common.RDB.ZRem(context.Background(), key, taskID).Err(); err != nil {
			logger.LogError(context.Background(), fmt.Sprintf("release submit occupancy %s %s: %v", key, taskID, err))
		}
		return
	}
	localLimits.mu.Lock()
	defer localLimits.mu.Unlock()
	if set := localLimits.occupancy[key]; set != nil {
		delete(set, taskID)
		if len(set) == 0 {
			delete(localLimits.occupancy, key)
		}
	}
}

// ReleaseTaskSubmitSlot 在任务成功、失败或超时退款时释放占用量。
func ReleaseTaskSubmitSlot(task *model.Task) {
	if task == nil || !task.PrivateData.SubmitSlotHeld {
		return
	}
	modelName := task.Properties.OriginModelName
	if modelName == "" && task.PrivateData.BillingContext != nil {
		modelName = task.PrivateData.BillingContext.OriginModelName
	}
	ReleaseSubmitOccupancy(task.ChannelId, modelName, task.TaskID)
	task.PrivateData.SubmitSlotHeld = false
}

// ReconcileSubmitOccupancy 清掉已经结束或丢失的占用量，避免进程中断后名额不还。
func ReconcileSubmitOccupancy(ctx context.Context) {
	if redisReady() {
		reconcileRedisOccupancy(ctx)
		return
	}
	reconcileLocalOccupancy(ctx)
}

func redisReady() bool {
	return common.RedisEnabled && common.RDB != nil
}

func occupancyKey(channelID int, modelName string) string {
	return fmt.Sprintf("%s%d:%s", submitOccupancyPrefix, channelID, url.QueryEscape(modelName))
}

func windowRedisKey(channelID int, modelName string, windowSec int) (string, int64) {
	if windowSec <= 0 {
		windowSec = dto.DefaultSubmitWindow
	}
	bucket := submitLimitNow().Unix() / int64(windowSec)
	return fmt.Sprintf("submit_win:%d:%s:%d", channelID, url.QueryEscape(modelName), bucket), bucket
}

func windowLocalKey(channelID int, modelName string) string {
	return fmt.Sprintf("submit_win:%d:%s", channelID, url.QueryEscape(modelName))
}

const occupancyAcquireScript = `
local limit = tonumber(ARGV[1])
local now = tonumber(ARGV[2])
local member = ARGV[3]
if redis.call('ZSCORE', KEYS[1], member) then
  return 1
end
local n = redis.call('ZCARD', KEYS[1])
if n >= limit then
  return 0
end
redis.call('ZADD', KEYS[1], now, member)
return 1
`

func acquireOccupancy(channelID int, modelName, taskID string, limit int) (bool, error) {
	key := occupancyKey(channelID, modelName)
	if redisReady() {
		n, err := common.RDB.Eval(context.Background(), occupancyAcquireScript, []string{key}, limit, submitLimitNow().Unix(), taskID).Int()
		if err != nil {
			return false, err
		}
		return n == 1, nil
	}
	localLimits.mu.Lock()
	defer localLimits.mu.Unlock()
	set := localLimits.occupancy[key]
	if set == nil {
		set = map[string]int64{}
		localLimits.occupancy[key] = set
	}
	if _, exists := set[taskID]; exists {
		return true, nil
	}
	if len(set) >= limit {
		return false, nil
	}
	set[taskID] = submitLimitNow().Unix()
	return true, nil
}

func acquireWindow(channelID int, modelName string, limit, windowSec int) (string, bool, error) {
	if windowSec <= 0 {
		windowSec = dto.DefaultSubmitWindow
	}
	if redisReady() {
		key, _ := windowRedisKey(channelID, modelName, windowSec)
		ctx := context.Background()
		n, err := common.RDB.Incr(ctx, key).Result()
		if err != nil {
			return key, false, err
		}
		if n == 1 {
			_ = common.RDB.Expire(ctx, key, time.Duration(windowSec)*time.Second+time.Second).Err()
		}
		if n > int64(limit) {
			_ = common.RDB.Decr(ctx, key).Err()
			return key, false, nil
		}
		return key, true, nil
	}
	key := windowLocalKey(channelID, modelName)
	_, bucket := windowRedisKey(channelID, modelName, windowSec)
	localLimits.mu.Lock()
	defer localLimits.mu.Unlock()
	state := localLimits.windows[key]
	if state.bucket != bucket {
		state = windowCounter{bucket: bucket}
	}
	if state.count >= limit {
		localLimits.windows[key] = state
		return key, false, nil
	}
	state.count++
	localLimits.windows[key] = state
	return key, true, nil
}

func undoWindow(key string) {
	if key == "" {
		return
	}
	if redisReady() {
		_ = common.RDB.Decr(context.Background(), key).Err()
		return
	}
	localLimits.mu.Lock()
	defer localLimits.mu.Unlock()
	state := localLimits.windows[key]
	if state.count > 0 {
		state.count--
	}
	localLimits.windows[key] = state
}

type windowCounter struct {
	bucket int64
	count  int
}

type submitLimiter struct {
	mu        sync.Mutex
	occupancy map[string]map[string]int64
	windows   map[string]windowCounter
	dispatch  map[string]time.Time
}

var localLimits = newSubmitLimiter()

func newSubmitLimiter() *submitLimiter {
	return &submitLimiter{
		occupancy: map[string]map[string]int64{},
		windows:   map[string]windowCounter{},
		dispatch:  map[string]time.Time{},
	}
}

func resetSubmitLimiter() {
	localLimits = newSubmitLimiter()
}

// TryDispatchLock 保证同一个本地排队任务不会被两个调度同时提交。
func TryDispatchLock(taskID string) bool {
	if taskID == "" {
		return false
	}
	if redisReady() {
		ok, err := common.RDB.SetNX(context.Background(), "submit_dispatch:"+taskID, "1", 2*time.Minute).Result()
		return err == nil && ok
	}
	now := submitLimitNow()
	localLimits.mu.Lock()
	defer localLimits.mu.Unlock()
	if until, ok := localLimits.dispatch[taskID]; ok && until.After(now) {
		return false
	}
	localLimits.dispatch[taskID] = now.Add(2 * time.Minute)
	return true
}

// UnlockDispatch 放开任务调度锁。
func UnlockDispatch(taskID string) {
	if taskID == "" {
		return
	}
	if redisReady() {
		_ = common.RDB.Del(context.Background(), "submit_dispatch:"+taskID).Err()
		return
	}
	localLimits.mu.Lock()
	defer localLimits.mu.Unlock()
	delete(localLimits.dispatch, taskID)
}

func reconcileRedisOccupancy(ctx context.Context) {
	var cursor uint64
	for i := 0; i < 5; i++ {
		keys, next, err := common.RDB.Scan(ctx, cursor, submitOccupancyPrefix+"*", 20).Result()
		if err != nil {
			logger.LogError(ctx, "reconcile submit occupancy scan: "+err.Error())
			return
		}
		for _, key := range keys {
			members, zerr := common.RDB.ZRangeWithScores(ctx, key, 0, 100).Result()
			if zerr != nil {
				continue
			}
			for _, member := range members {
				taskID, _ := member.Member.(string)
				if taskID == "" {
					continue
				}
				if occupancyStale(taskID, int64(member.Score)) {
					_ = common.RDB.ZRem(ctx, key, taskID).Err()
				}
			}
		}
		cursor = next
		if cursor == 0 {
			return
		}
	}
}

func reconcileLocalOccupancy(ctx context.Context) {
	localLimits.mu.Lock()
	snapshot := make(map[string]map[string]int64, len(localLimits.occupancy))
	for key, set := range localLimits.occupancy {
		copied := make(map[string]int64, len(set))
		for id, ts := range set {
			copied[id] = ts
		}
		snapshot[key] = copied
	}
	localLimits.mu.Unlock()

	for key, set := range snapshot {
		for taskID, ts := range set {
			if !occupancyStale(taskID, ts) {
				continue
			}
			localLimits.mu.Lock()
			if current := localLimits.occupancy[key]; current != nil {
				delete(current, taskID)
				if len(current) == 0 {
					delete(localLimits.occupancy, key)
				}
			}
			localLimits.mu.Unlock()
		}
	}
	_ = ctx
}

func occupancyStale(taskID string, acquiredAt int64) bool {
	task, exist, err := model.GetByOnlyTaskId(taskID)
	if err != nil {
		return false
	}
	if !exist || task == nil {
		return acquiredAt > 0 && submitLimitNow().Unix()-acquiredAt > 10*60
	}
	if task.Status == model.TaskStatusSuccess || task.Status == model.TaskStatusFailure {
		return true
	}
	if !task.PrivateData.SubmitSlotHeld && !task.AwaitingSubmit() {
		return true
	}
	return false
}
