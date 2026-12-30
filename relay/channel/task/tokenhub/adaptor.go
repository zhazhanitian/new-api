package tokenhub

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

type TaskAdaptor struct {
	taskcommon.BaseBilling
	baseURL string
	apiKey  string
}

func (a *TaskAdaptor) Init(info *relaycommon.RelayInfo) {
	a.baseURL = strings.TrimRight(info.ChannelBaseUrl, "/")
	if a.baseURL == "" {
		a.baseURL = DefaultBase
	}
	a.apiKey = info.ApiKey
}

func (a *TaskAdaptor) ValidateRequestAndSetAction(c *gin.Context, info *relaycommon.RelayInfo) *dto.TaskError {
	return relaycommon.Validate3DTaskRequest(c, info)
}

func (a *TaskAdaptor) EstimateBilling(c *gin.Context, info *relaycommon.RelayInfo) map[string]float64 {
	req, err := relaycommon.Get3DTaskRequest(c)
	if err != nil {
		return nil
	}
	meta := parseMetadata(req.Metadata)
	modelName := info.UpstreamModelName
	if modelName == "" {
		modelName = req.Model
	}
	if !isCreditModel(modelName) {
		return nil
	}
	credits := estimateCredits(modelName, req, meta)
	if credits <= 0 {
		return nil
	}
	return map[string]float64{"credits": float64(credits)}
}

func (a *TaskAdaptor) AdjustBillingOnComplete(task *model.Task, _ *relaycommon.TaskInfo) int {
	if !isCreditModel(task.Properties.OriginModelName) && !isCreditModel(task.Properties.UpstreamModelName) {
		return 0
	}
	return adjustCreditBilling(task)
}

func (a *TaskAdaptor) BuildRequestURL(_ *relaycommon.RelayInfo) (string, error) {
	return a.baseURL + SubmitPath, nil
}

func (a *TaskAdaptor) BuildRequestHeader(_ *gin.Context, req *http.Request, _ *relaycommon.RelayInfo) error {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	return nil
}

func (a *TaskAdaptor) BuildRequestBody(c *gin.Context, info *relaycommon.RelayInfo) (io.Reader, error) {
	req, err := relaycommon.Get3DTaskRequest(c)
	if err != nil {
		return nil, err
	}
	meta := parseMetadata(req.Metadata)
	modelName := info.UpstreamModelName
	if modelName == "" {
		modelName = req.Model
	}
	payload, buildErr := buildSubmitPayload(modelName, req, meta)
	if buildErr != nil {
		return nil, buildErr
	}

	if isCreditModel(modelName) {
		credits := estimateCredits(modelName, req, meta)
		info.EstimatedCredits = float64(credits)
		info.AllowCompleteAdjustment = true
	} else {
		info.EstimatedCredits = estimateRodinCNY(req, meta)
		info.AllowCompleteAdjustment = false
	}
	info.QuotaPerUnit = common.QuotaPerUnit
	if meta.FileFormat != "" {
		info.ReqFileFormat = meta.FileFormat
	}

	data, marshalErr := common.Marshal(payload)
	if marshalErr != nil {
		return nil, marshalErr
	}
	logger.LogInfo(c, fmt.Sprintf("[tokenhub-3d] submit request: model=%s body=%s", modelName, string(data)))
	return bytes.NewReader(data), nil
}

func (a *TaskAdaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (*http.Response, error) {
	return channel.DoTaskApiRequest(a, c, info, requestBody)
}

func (a *TaskAdaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (taskID string, taskData []byte, taskErr *dto.TaskError) {
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		taskErr = service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusInternalServerError)
		return
	}
	_ = resp.Body.Close()
	logger.LogInfo(c, fmt.Sprintf("[tokenhub-3d] submit response: status=%d body=%s", resp.StatusCode, string(responseBody)))

	var raw map[string]any
	if err := common.Unmarshal(responseBody, &raw); err != nil {
		taskErr = service.TaskErrorWrapper(errors.Wrapf(err, "body: %s", responseBody), "unmarshal_response_failed", http.StatusInternalServerError)
		return
	}
	if resp.StatusCode >= 400 {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("%s", extractErrorMessage(raw)), "upstream_error", resp.StatusCode)
		return
	}
	if msg := extractErrorMessage(raw); raw["error"] != nil && msg != "" {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("%s", msg), "upstream_error", http.StatusBadRequest)
		return
	}
	id, _ := raw["id"].(string)
	if id == "" {
		taskErr = service.TaskErrorWrapper(fmt.Errorf("task id is empty, body: %s", responseBody), "invalid_response", http.StatusInternalServerError)
		return
	}

	submitResp := map[string]interface{}{
		"task_id": info.PublicTaskID,
		"status":  "QUEUED",
		"object":  "3d.generation",
		"model":   info.OriginModelName,
	}
	respBytes, _ := common.Marshal(submitResp)
	c.Data(http.StatusOK, "application/json", respBytes)
	return id, responseBody, nil
}

func (a *TaskAdaptor) FetchTask(baseUrl, key string, body map[string]any, proxy string) (*http.Response, error) {
	taskID, _ := body["task_id"].(string)
	modelName, _ := body["req_key"].(string)
	if strings.TrimSpace(modelName) == "" {
		modelName, _ = body["model"].(string)
	}
	if strings.TrimSpace(baseUrl) == "" {
		baseUrl = DefaultBase
	}
	payload, err := common.Marshal(map[string]string{
		"model": modelName,
		"id":    taskID,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(baseUrl, "/")+QueryPath, bytes.NewBuffer(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	client, err := service.GetHttpClientWithProxy(proxy)
	if err != nil {
		return nil, fmt.Errorf("get http client failed: %w", err)
	}
	return client.Do(req)
}

func (a *TaskAdaptor) ParseTaskResult(respBody []byte) (*relaycommon.TaskInfo, error) {
	return parseTaskResult(respBody)
}

func (a *TaskAdaptor) ConvertToOpenAI3DTask(originTask *model.Task) ([]byte, error) {
	return convertToOpenAI3DTask(originTask)
}

func (a *TaskAdaptor) GetModelList() []string {
	return ModelList
}

func (a *TaskAdaptor) GetChannelName() string {
	return ChannelName
}
