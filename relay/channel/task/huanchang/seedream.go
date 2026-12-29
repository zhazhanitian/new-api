package huanchang

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	hcimage "github.com/QuantumNous/new-api/relay/channel/huanchang"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func (a *TaskAdaptor) seedreamUpstreamModel(info *relaycommon.RelayInfo, names ...string) (string, bool) {
	baseURL := a.baseURL
	if info != nil && info.ChannelBaseUrl != "" {
		baseURL = info.ChannelBaseUrl
	}
	return hcimage.SeedreamModelFromBase(baseURL, names...)
}

func seedreamCandidates(info *relaycommon.RelayInfo, names ...string) []string {
	out := append([]string(nil), names...)
	if info != nil {
		out = append(out, info.UpstreamModelName, info.OriginModelName)
	}
	return out
}

func (a *TaskAdaptor) validateSeedreamTask(c *gin.Context, info *relaycommon.RelayInfo, rawReq relaycommon.TaskSubmitReq) *dto.TaskError {
	req := rawReq
	if c.GetInt("relay_mode") == relayconstant.RelayModeImageTaskSubmit {
		if _, exists := c.Get("task_request"); !exists {
			if taskErr := relaycommon.ValidateImageTaskRequest(c, info); taskErr != nil {
				return taskErr
			}
		}
		stored, err := relaycommon.GetTaskRequest(c)
		if err != nil {
			return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
		}
		req = stored
	} else {
		mergeLegacyExtraFields(c, &req)
		if len(req.Images) == 0 && strings.TrimSpace(req.Image) != "" {
			req.Images = []string{strings.TrimSpace(req.Image)}
		}
		model, _ := a.seedreamUpstreamModel(info, seedreamCandidates(info, req.Model, c.GetString("original_model"))...)
		n := req.N
		fields, err := relaycommon.NormalizeImageFields(model, relaycommon.ImageFields{
			Size:         req.Size,
			Resolution:   req.Resolution,
			Ratio:        req.Ratio,
			Quality:      req.Quality,
			OutputFormat: req.OutputFormat,
			N:            n,
		}, true)
		if err != nil {
			return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
		}
		req.Size = fields.Size
		req.Resolution = fields.Resolution
		req.Ratio = fields.Ratio
		req.Quality = fields.Quality
		req.OutputFormat = fields.OutputFormat
	}

	model, ok := a.seedreamUpstreamModel(info, seedreamCandidates(info, req.Model, c.GetString("original_model"))...)
	if !ok {
		return service.TaskErrorWrapperLocal(fmt.Errorf("unsupported huanchang seedream model"), "invalid_request", http.StatusBadRequest)
	}
	in := hcimage.SeedreamInputFromTaskReq(model, &req)
	if err := hcimage.ValidateSeedreamInput(in); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}

	if info != nil {
		info.Action = constant.TaskActionImageGenerate
		info.AllowCompleteAdjustment = false
	}
	c.Set("task_request", req)
	return nil
}

// mergeLegacyExtraFields 让旧 /v1/image-tasks/submit 也兼容顶层 extra_fields，同时不覆盖 metadata 里已有的键。
func mergeLegacyExtraFields(c *gin.Context, req *relaycommon.TaskSubmitReq) {
	if req == nil || c == nil {
		return
	}
	storage, err := common.GetBodyStorage(c)
	if err != nil {
		return
	}
	rawBody, err := storage.Bytes()
	if err != nil || len(rawBody) == 0 {
		return
	}
	var bodyMap map[string]json.RawMessage
	if err := common.Unmarshal(rawBody, &bodyMap); err != nil {
		return
	}
	rawExtra, ok := bodyMap["extra_fields"]
	if !ok || len(rawExtra) == 0 {
		return
	}
	var extraMap map[string]interface{}
	if err := common.Unmarshal(rawExtra, &extraMap); err != nil || len(extraMap) == 0 {
		return
	}
	if req.Metadata == nil {
		req.Metadata = make(map[string]interface{}, len(extraMap))
	}
	for k, v := range extraMap {
		if _, exists := req.Metadata[k]; !exists {
			req.Metadata[k] = v
		}
	}
}

func (a *TaskAdaptor) IsBackgroundSubmit(modelName string) bool {
	_, ok := a.seedreamUpstreamModel(nil, modelName)
	return ok
}

// ExecuteBackgroundTask 后台 goroutine 调用欢畅国内同步生图接口，MUST NOT 写 gin.Context。
func (a *TaskAdaptor) ExecuteBackgroundTask(info *relaycommon.RelayInfo) (string, []byte, error) {
	if info == nil || info.BackgroundTaskReq == nil {
		return "", nil, fmt.Errorf("background task request not set in relay info")
	}
	req := info.BackgroundTaskReq
	model, ok := a.seedreamUpstreamModel(info, info.UpstreamModelName, req.Model, info.OriginModelName)
	if !ok {
		return a.TaskAdaptor.ExecuteBackgroundTask(info)
	}

	in := hcimage.SeedreamInputFromTaskReq(model, req)
	data, err := hcimage.BuildSeedreamRequestBody(in)
	if err != nil {
		return "", nil, fmt.Errorf("build seedream request failed: %w", err)
	}
	info.UpstreamRequestBody = data

	baseURL := info.ChannelBaseUrl
	if baseURL == "" {
		baseURL = a.baseURL
	}
	apiURL := hcimage.SeedreamRequestURL(baseURL)
	logger.LogInfo(context.Background(), fmt.Sprintf("[huanchang-seedream] background request: model=%s url=%s body=%s", model, apiURL, string(data)))

	httpReq, err := http.NewRequest(http.MethodPost, apiURL, bytes.NewReader(data))
	if err != nil {
		return "", nil, fmt.Errorf("create http request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+info.ApiKey)

	client, err := service.GetHttpClientWithProxy(info.ChannelSetting.Proxy)
	if err != nil {
		return "", nil, fmt.Errorf("create http client failed: %w", err)
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", nil, fmt.Errorf("image generation request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, fmt.Errorf("read response body failed: %w", err)
	}
	logger.LogInfo(context.Background(), fmt.Sprintf("[huanchang-seedream] background response: status=%d body=%s", resp.StatusCode, string(responseBody)))

	if resp.StatusCode != http.StatusOK {
		return "", responseBody, fmt.Errorf("image generation API returned status %d: %s", resp.StatusCode, truncateSeedreamLog(string(responseBody), 512))
	}
	result, err := hcimage.ParseSeedreamResponse(responseBody)
	if err != nil {
		return "", responseBody, err
	}
	return result.FirstResult, responseBody, nil
}

func truncateSeedreamLog(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
