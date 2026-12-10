package huanchang

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	portraitSvc "github.com/QuantumNous/new-api/service/portrait"

	"github.com/gin-gonic/gin"
)

const wanTaskPath = "/video/generation/tasks"

// 万相 3.0 走 DashScope 新版异步视频协议，和 Seedance 的 /v3/video/tasks 不是同一套报文。
func isWan30(modelName string) bool {
	switch strings.TrimSpace(modelName) {
	case "wan3.0-video", "wan3.0-video-prime":
		return true
	default:
		return false
	}
}

func isDashScopeVideo(modelName string) bool {
	return isWan30(modelName) || isHappyWan(modelName)
}

func wanUpstreamModel(info *relaycommon.RelayInfo) string {
	return dashScopeUpstreamModel(info)
}

func dashScopeUpstreamModel(info *relaycommon.RelayInfo) string {
	if info == nil {
		return ""
	}
	if info.IsModelMapped && isDashScopeVideo(info.UpstreamModelName) {
		return strings.TrimSpace(info.UpstreamModelName)
	}
	if isDashScopeVideo(info.UpstreamModelName) {
		return strings.TrimSpace(info.UpstreamModelName)
	}
	if isDashScopeVideo(info.OriginModelName) {
		return strings.TrimSpace(info.OriginModelName)
	}
	return ""
}

func dashScopeModelOf(info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) string {
	if modelName := dashScopeUpstreamModel(info); modelName != "" {
		return modelName
	}
	if isDashScopeVideo(req.Model) {
		return strings.TrimSpace(req.Model)
	}
	return strings.TrimSpace(req.Model)
}

type wanRequest struct {
	Model      string         `json:"model"`
	Input      wanInput       `json:"input"`
	Parameters *wanParameters `json:"parameters,omitempty"`
}

type wanInput struct {
	Prompt string     `json:"prompt,omitempty"`
	Media  []wanMedia `json:"media,omitempty"`
}

type wanMedia struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type wanParameters struct {
	Resolution   string `json:"resolution,omitempty"`
	Ratio        string `json:"ratio,omitempty"`
	Duration     *int   `json:"duration,omitempty"`
	Audio        *bool  `json:"audio,omitempty"`
	PromptExtend *bool  `json:"prompt_extend,omitempty"`
	Seed         *int   `json:"seed,omitempty"`
	Watermark    *bool  `json:"watermark,omitempty"`
}

func (a *TaskAdaptor) validateWan(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) *dto.TaskError {
	if len(req.Images) == 0 && strings.TrimSpace(req.Image) != "" {
		req.Images = []string{req.Image}
	}
	relaycommon.NormalizeVideoResolutionRatio(&req)
	if _, err := buildWanRequest(req, wanModelOf(info, req)); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	info.Action = constant.TaskActionGenerate
	c.Set("task_request", req)
	return nil
}

func wanModelOf(info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) string {
	if modelName := wanUpstreamModel(info); modelName != "" {
		return modelName
	}
	if isWan30(req.Model) {
		return strings.TrimSpace(req.Model)
	}
	return strings.TrimSpace(req.Model)
}

func buildWanRequest(req relaycommon.TaskSubmitReq, modelName string) (*wanRequest, error) {
	media, err := wanMediaFromRequest(req, "万相 3.0")
	if err != nil {
		return nil, err
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" && len(media) == 0 {
		return nil, fmt.Errorf("万相 3.0 至少要传 prompt，或一张图片、视频、音频")
	}
	if err := validateWanMedia(media, req.Metadata); err != nil {
		return nil, err
	}

	body := &wanRequest{
		Model: modelName,
		Input: wanInput{Prompt: prompt, Media: media},
	}
	params := &wanParameters{}
	used := false
	if resolution := wanResolution(req.Resolution); resolution != "" {
		params.Resolution = resolution
		used = true
	}
	if ratio := strings.TrimSpace(req.Ratio); ratio != "" {
		params.Ratio = ratio
		used = true
	}
	if duration, ok := wanDuration(req); ok {
		params.Duration = &duration
		used = true
	}
	if audio, ok := taskcommon.GenerateAudioEnabled(req.Metadata); ok {
		params.Audio = &audio
		used = true
	}
	if extend, ok := taskcommon.PromptExtendEnabled(req.Metadata); ok {
		params.PromptExtend = &extend
		used = true
	}
	if req.Seed != nil {
		seed := *req.Seed
		params.Seed = &seed
		used = true
	}
	if watermark, ok := metadataBool(req.Metadata, "watermark"); ok {
		params.Watermark = &watermark
		used = true
	} else if req.Watermark != nil {
		params.Watermark = req.Watermark
		used = true
	}
	if used {
		body.Parameters = params
	}
	if wanMediaHas(media, "file", "link") && (body.Parameters == nil || body.Parameters.PromptExtend == nil) {
		if body.Parameters == nil {
			body.Parameters = &wanParameters{}
		}
		extend := true
		body.Parameters.PromptExtend = &extend
	}
	return body, nil
}

func wanMediaHas(media []wanMedia, types ...string) bool {
	for _, item := range media {
		for _, mediaType := range types {
			if item.Type == mediaType {
				return true
			}
		}
	}
	return false
}

func wanMediaFromRequest(req relaycommon.TaskSubmitReq, label string) ([]wanMedia, error) {
	items := taskcommon.NormalizeVideoContent(req)
	media := make([]wanMedia, 0, len(items))
	for _, item := range items {
		mediaType := wanMediaType(item)
		if mediaType == "" || strings.TrimSpace(item.URL) == "" {
			continue
		}
		if err := rejectPortraitAsset(item.URL, label); err != nil {
			return nil, err
		}
		media = append(media, wanMedia{Type: mediaType, URL: item.URL})
	}
	extra, err := metadataMedia(req.Metadata, label)
	if err != nil {
		return nil, err
	}
	for _, item := range extra {
		if err := rejectPortraitAsset(item.URL, label); err != nil {
			return nil, err
		}
		media = append(media, item)
	}
	return media, nil
}

func wanMediaType(item taskcommon.VideoContentItem) string {
	switch item.Type {
	case taskcommon.VideoContentImage:
		switch item.Role {
		case taskcommon.VideoRoleFirstFrame, taskcommon.VideoRoleLastFrame, taskcommon.VideoRoleReferenceImage:
			return item.Role
		default:
			return taskcommon.VideoRoleReferenceImage
		}
	case taskcommon.VideoContentVideo:
		return taskcommon.VideoRoleReferenceVideo
	case taskcommon.VideoContentAudio:
		return taskcommon.VideoRoleReferenceAudio
	default:
		return ""
	}
}

func metadataMedia(metadata map[string]interface{}, label string) ([]wanMedia, error) {
	if metadata == nil {
		return nil, nil
	}
	raw, ok := metadata["media"]
	if !ok || raw == nil {
		return nil, nil
	}
	encoded, err := common.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var rows []wanMedia
	if err := common.Unmarshal(encoded, &rows); err != nil {
		return nil, fmt.Errorf("metadata.media 格式不正确")
	}
	out := make([]wanMedia, 0, len(rows))
	for _, row := range rows {
		row.Type = strings.TrimSpace(row.Type)
		row.URL = strings.TrimSpace(row.URL)
		if row.Type == "" || row.URL == "" {
			continue
		}
		switch row.Type {
		case "file", "link", "first_frame", "last_frame", "reference_image", "reference_video", "reference_audio":
			out = append(out, row)
		default:
			return nil, fmt.Errorf("%s 不认识的素材类型 %s", label, row.Type)
		}
	}
	return out, nil
}

func validateWanMedia(media []wanMedia, metadata map[string]interface{}) error {
	hasFrame := false
	hasRef := false
	hasFile := false
	hasLink := false
	for _, item := range media {
		switch item.Type {
		case "first_frame", "last_frame":
			hasFrame = true
		case "reference_image", "reference_video", "reference_audio", "file", "link":
			hasRef = true
		}
		if item.Type == "file" {
			hasFile = true
		}
		if item.Type == "link" {
			hasLink = true
		}
	}
	if hasFrame && hasRef {
		return fmt.Errorf("首帧或尾帧不能和参考素材、文件、网页同时使用")
	}
	if hasFile && hasLink {
		return fmt.Errorf("文件和网页链接不能同时传入")
	}
	if hasFile || hasLink {
		if extend, ok := taskcommon.PromptExtendEnabled(metadata); ok && !extend {
			return fmt.Errorf("传入文件或网页时必须开启 prompt_extend")
		}
	}
	return nil
}

func rejectPortraitAsset(url, label string) error {
	assetID, ok := portraitSvc.ParseAssetURL(url)
	if !ok {
		return nil
	}
	return fmt.Errorf("%s 不支持素材 ID（asset://%s）。请改为传入公网可访问的地址", label, assetID)
}

func wanResolution(resolution string) string {
	resolution = strings.TrimSpace(resolution)
	if resolution == "" {
		return ""
	}
	resolution = strings.ToUpper(resolution)
	switch resolution {
	case "480", "720", "1080":
		return resolution + "P"
	default:
		return resolution
	}
}

func wanDuration(req relaycommon.TaskSubmitReq) (int, bool) {
	if sec, err := strconv.Atoi(strings.TrimSpace(req.Seconds)); err == nil && (sec > 0 || sec == -1) {
		return sec, true
	}
	if req.Duration > 0 || req.Duration == -1 {
		return req.Duration, true
	}
	return 0, false
}

func metadataBool(metadata map[string]interface{}, key string) (bool, bool) {
	if metadata == nil {
		return false, false
	}
	value, ok := metadata[key]
	if !ok {
		return false, false
	}
	switch typed := value.(type) {
	case bool:
		return typed, true
	default:
		return false, false
	}
}

func (a *TaskAdaptor) buildWanBody(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (io.Reader, error) {
	modelName := wanModelOf(info, req)
	body, err := buildWanRequest(req, modelName)
	if err != nil {
		return nil, err
	}
	a.wanModel = modelName
	data, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	logger.LogInfo(c, fmt.Sprintf("[huanchang-wan] submit request: body=%s", string(data)))
	return bytes.NewReader(data), nil
}

func (a *TaskAdaptor) doWanResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (string, []byte, *dto.TaskError) {
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusInternalServerError)
	}
	_ = resp.Body.Close()
	logger.LogInfo(c, fmt.Sprintf("[huanchang-wan] submit response: status=%d body=%s", resp.StatusCode, string(responseBody)))

	taskID := wanCreatedTaskID(responseBody)
	if taskID == "" {
		return "", nil, service.TaskErrorWrapper(fmt.Errorf("task_id is empty: %s", responseBody), "invalid_response", http.StatusInternalServerError)
	}

	publicID := ""
	if info != nil {
		publicID = info.PublicTaskID
	}
	ov := dto.NewOpenAIVideo()
	ov.ID = publicID
	ov.TaskID = publicID
	ov.CreatedAt = time.Now().Unix()
	if info != nil {
		ov.Model = info.OriginModelName
	}
	c.JSON(http.StatusOK, ov)
	return taskID, responseBody, nil
}

func wanCreatedTaskID(body []byte) string {
	var payload struct {
		Output struct {
			TaskID string `json:"task_id"`
		} `json:"output"`
		Data struct {
			TaskID string `json:"taskId"`
		} `json:"data"`
	}
	if err := common.Unmarshal(body, &payload); err != nil {
		return ""
	}
	if payload.Output.TaskID != "" {
		return payload.Output.TaskID
	}
	return payload.Data.TaskID
}

type wanQueryEnvelope struct {
	Msg  string        `json:"msg"`
	Data *wanQueryData `json:"data"`
}

type wanQueryData struct {
	Status     string         `json:"status"`
	Progress   int            `json:"progress"`
	ResultURL  string         `json:"resultUrl"`
	FailReason string         `json:"failReason"`
	TokenUsage *wanTokenUsage `json:"tokenUsage"`
}

type wanTokenUsage struct {
	OutputTokens int `json:"outputTokens"`
	TotalTokens  int `json:"totalTokens"`
}

func parseWanQuery(body []byte) (*relaycommon.TaskInfo, bool, error) {
	var envelope wanQueryEnvelope
	if err := common.Unmarshal(body, &envelope); err != nil || envelope.Data == nil || strings.TrimSpace(envelope.Data.Status) == "" {
		return nil, false, err
	}
	data := envelope.Data
	info := &relaycommon.TaskInfo{Code: 0}
	progress := data.Progress
	switch strings.ToUpper(strings.TrimSpace(data.Status)) {
	case "PENDING":
		info.Status = model.TaskStatusQueued
		if progress == 0 {
			progress = 10
		}
	case "RUNNING":
		info.Status = model.TaskStatusInProgress
		if progress == 0 {
			progress = 50
		}
	case "SUCCESS":
		info.Status = model.TaskStatusSuccess
		info.Url = data.ResultURL
		progress = 100
		if data.TokenUsage != nil {
			info.CompletionTokens = data.TokenUsage.OutputTokens
			info.TotalTokens = data.TokenUsage.TotalTokens
		}
	case "FAILED", "CANCELLED":
		info.Status = model.TaskStatusFailure
		info.Reason = data.FailReason
		if info.Reason == "" {
			info.Reason = envelope.Msg
		}
		progress = 100
	default:
		info.Status = model.TaskStatusInProgress
		if progress == 0 {
			progress = 30
		}
	}
	info.Progress = strconv.Itoa(progress) + "%"
	return info, true, nil
}
