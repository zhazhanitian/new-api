package huanchang

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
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

	"github.com/gin-gonic/gin"
)

const (
	klingTextPath   = "/kling/v3/text-to-video"
	klingImagePath  = "/kling/v3/image-to-video"
	klingTurboText  = "/kling/turbo/text-to-video"
	klingTurboImage = "/kling/turbo/image-to-video"
	klingOmniPath   = "/kling/omni"
	klingQueryPath  = "/kling/tasks"
)

// klingSubmitPath 按欢畅新版协议选择创建地址。model 必须和路径一致。
func klingSubmitPath(model string, image bool) string {
	switch model {
	case "kling-video-v3-turbo":
		if image {
			return klingTurboImage
		}
		return klingTurboText
	case "kling-video-v3-omni":
		return klingOmniPath
	default:
		if image {
			return klingImagePath
		}
		return klingTextPath
	}
}

// 对外名沿用腾讯渠道：kling-video-3.0 / 3.0-omni / 3.0-turbo。
// 欢畅新版协议的模型名是 kling-video-v3 / v3-omni / v3-turbo。
func klingUpstreamName(modelName string) (string, bool) {
	switch strings.TrimSpace(withoutHC(modelName)) {
	case "kling-video-3.0", "kling-video-v3":
		return "kling-video-v3", true
	case "kling-video-3.0-omni", "kling-video-v3-omni":
		return "kling-video-v3-omni", true
	case "kling-video-3.0-turbo", "kling-video-v3-turbo":
		return "kling-video-v3-turbo", true
	default:
		return "", false
	}
}

func isKlingV3(modelName string) bool {
	_, ok := klingUpstreamName(modelName)
	return ok
}

func klingUpstreamModel(info *relaycommon.RelayInfo) string {
	if info == nil {
		return ""
	}
	if info.ChannelMeta != nil {
		if name, ok := klingUpstreamName(info.UpstreamModelName); ok {
			return name
		}
	}
	if name, ok := klingUpstreamName(info.OriginModelName); ok {
		return name
	}
	return ""
}

type klingRequest struct {
	Model    string         `json:"model"`
	Prompt   string         `json:"prompt,omitempty"`
	Contents []klingContent `json:"contents,omitempty"`
	Settings *klingSettings `json:"settings,omitempty"`
}

type klingContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	URL  string `json:"url,omitempty"`
}

type klingSettings struct {
	Resolution           string `json:"resolution,omitempty"`
	AspectRatio          string `json:"aspect_ratio,omitempty"`
	Duration             *int   `json:"duration,omitempty"`
	Audio                string `json:"audio,omitempty"`
	CharacterOrientation string `json:"character_orientation,omitempty"`
}

func (a *TaskAdaptor) validateKling(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) *dto.TaskError {
	if len(req.Images) == 0 && strings.TrimSpace(req.Image) != "" {
		req.Images = []string{req.Image}
	}
	relaycommon.NormalizeVideoResolutionRatio(&req)
	upstream := klingModelOf(info, req)
	if _, err := buildKlingRequest(req, upstream); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	info.Action = constant.TaskActionGenerate
	c.Set("task_request", req)
	return nil
}

func (a *TaskAdaptor) buildKlingBody(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (io.Reader, error) {
	upstream := klingModelOf(info, req)
	body, err := buildKlingRequest(req, upstream)
	if err != nil {
		return nil, err
	}
	a.klingModel = upstream
	a.klingImage = len(body.Contents) > 0
	data, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	logger.LogInfo(c, fmt.Sprintf("[huanchang-kling] submit request: body=%s", string(data)))
	return bytes.NewReader(data), nil
}

func klingModelOf(info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) string {
	if name := klingUpstreamModel(info); name != "" {
		return name
	}
	if name, ok := klingUpstreamName(req.Model); ok {
		return name
	}
	return "kling-video-v3"
}

func buildKlingRequest(req relaycommon.TaskSubmitReq, upstream string) (*klingRequest, error) {
	scene, err := klingScene(req.Metadata)
	if err != nil {
		return nil, err
	}
	motion := scene == "motion_control"
	contents, hasFirst, hasRefVideo, err := klingContents(req, motion)
	if err != nil {
		return nil, err
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" && len(contents) == 0 {
		return nil, fmt.Errorf("可灵需要 prompt，或一张图片、一段视频")
	}
	resolution, err := klingResolution(req.Resolution, upstream == "kling-video-v3-turbo")
	if err != nil {
		return nil, err
	}
	ratio, err := klingRatio(req.Ratio, hasFirst)
	if err != nil {
		return nil, err
	}
	audio, err := klingAudio(req.Metadata, hasRefVideo, motion)
	if err != nil {
		return nil, err
	}
	settings := &klingSettings{Resolution: resolution, AspectRatio: ratio, Audio: audio}
	if !motion {
		duration := klingDuration(req)
		settings.Duration = &duration
	}
	if motion {
		settings.CharacterOrientation = klingOrientation(req.Metadata)
	}
	body := &klingRequest{Model: upstream, Prompt: prompt, Contents: contents, Settings: settings}
	return body, nil
}

func klingScene(metadata map[string]interface{}) (string, error) {
	scene := strings.ToLower(strings.TrimSpace(metadataString(metadata, "scene_type")))
	switch scene {
	case "", "motion_control":
		return scene, nil
	case "avatar_i2v", "lip_sync":
		return "", fmt.Errorf("欢畅可灵暂不支持 scene_type %s", scene)
	default:
		return "", fmt.Errorf("可灵的 scene_type 只能是 motion_control、avatar_i2v、lip_sync")
	}
}

func klingContents(req relaycommon.TaskSubmitReq, motion bool) ([]klingContent, bool, bool, error) {
	contents := make([]klingContent, 0)
	hasFirst := false
	hasRefVideo := false
	for _, item := range taskcommon.NormalizeVideoContent(req) {
		url := strings.TrimSpace(item.URL)
		if item.Type == taskcommon.VideoContentText || url == "" {
			continue
		}
		if err := rejectPortraitAsset(url, "可灵"); err != nil {
			return nil, false, false, err
		}
		kind, refVideo, err := klingContentType(item, motion)
		if err != nil {
			return nil, false, false, err
		}
		if kind == "first_frame" {
			hasFirst = true
		}
		if refVideo {
			hasRefVideo = true
		}
		contents = append(contents, klingContent{Type: kind, URL: url})
	}
	return contents, hasFirst, hasRefVideo, nil
}

func klingContentType(item taskcommon.VideoContentItem, motion bool) (string, bool, error) {
	switch item.Type {
	case taskcommon.VideoContentImage:
		if motion {
			return "image", false, nil
		}
		switch item.Role {
		case "", taskcommon.VideoRoleReferenceImage:
			return "refer_image", false, nil
		case taskcommon.VideoRoleFirstFrame:
			return "first_frame", false, nil
		case taskcommon.VideoRoleLastFrame:
			return "last_frame", false, nil
		default:
			return "", false, fmt.Errorf("可灵图片的 role 只能是 first_frame、last_frame、reference_image")
		}
	case taskcommon.VideoContentVideo:
		if motion {
			return "video", true, nil
		}
		if item.Role != "" && item.Role != taskcommon.VideoRoleReferenceVideo {
			return "", false, fmt.Errorf("可灵视频的 role 只能是 reference_video")
		}
		if strings.EqualFold(item.ReferenceType, "base") {
			return "base_video", true, nil
		}
		return "feature_video", true, nil
	case taskcommon.VideoContentAudio:
		return "", false, fmt.Errorf("欢畅可灵暂不支持参考音频")
	default:
		return "", false, fmt.Errorf("可灵不支持的素材类型 %s", item.Type)
	}
}

func klingResolution(resolution string, turbo bool) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(resolution)) {
	case "", "720", "720P":
		return "720p", nil
	case "1080", "1080P":
		return "1080p", nil
	case "4K":
		if turbo {
			return "", fmt.Errorf("kling-video-3.0-turbo 不支持 4K")
		}
		return "4k", nil
	default:
		return "", fmt.Errorf("可灵分辨率只支持 720P、1080P、4K")
	}
}

func klingRatio(ratio string, hasFirst bool) (string, error) {
	if hasFirst {
		return "", nil
	}
	ratio = strings.TrimSpace(ratio)
	if ratio == "" {
		ratio = "16:9"
	}
	switch ratio {
	case "16:9", "9:16", "1:1":
		return ratio, nil
	default:
		return "", fmt.Errorf("可灵不支持的宽高比 %s", ratio)
	}
}

func klingDuration(req relaycommon.TaskSubmitReq) int {
	duration, ok := wanDuration(req)
	if !ok {
		return 5
	}
	if duration < 3 {
		return 3
	}
	if duration > 15 {
		return 15
	}
	return duration
}

func klingAudio(metadata map[string]interface{}, hasRefVideo, motion bool) (string, error) {
	enabled, ok := taskcommon.GenerateAudioEnabled(metadata)
	if motion {
		if !ok || !enabled {
			return "off", nil
		}
		return "original", nil
	}
	if hasRefVideo && ok && enabled {
		return "", fmt.Errorf("携带参考视频时不能开启音轨")
	}
	if !ok || !enabled {
		return "off", nil
	}
	return "native", nil
}

func klingOrientation(metadata map[string]interface{}) string {
	value := strings.ToLower(strings.TrimSpace(metadataString(metadata, "character_orientation")))
	switch value {
	case "image", "video":
		return value
	default:
		return ""
	}
}

func (a *TaskAdaptor) doKlingResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (string, []byte, *dto.TaskError) {
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusInternalServerError)
	}
	_ = resp.Body.Close()
	logger.LogInfo(c, fmt.Sprintf("[huanchang-kling] submit response: status=%d body=%s", resp.StatusCode, string(responseBody)))

	taskID := klingCreatedTaskID(responseBody)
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

func klingCreatedTaskID(body []byte) string {
	var payload struct {
		TaskID string `json:"task_id"`
		Data   struct {
			ID     string `json:"id"`
			TaskID string `json:"task_id"`
		} `json:"data"`
	}
	if err := common.Unmarshal(body, &payload); err != nil {
		return ""
	}
	if payload.Data.ID != "" {
		return payload.Data.ID
	}
	if payload.Data.TaskID != "" {
		return payload.Data.TaskID
	}
	return payload.TaskID
}

func parseKlingQuery(body []byte) (*relaycommon.TaskInfo, bool, error) {
	var envelope struct {
		Data []struct {
			Status  string `json:"status"`
			Message string `json:"message"`
			Outputs []struct {
				URL string `json:"url"`
			} `json:"outputs"`
		} `json:"data"`
	}
	if err := common.Unmarshal(body, &envelope); err != nil || len(envelope.Data) == 0 || strings.TrimSpace(envelope.Data[0].Status) == "" {
		return nil, false, err
	}
	task := envelope.Data[0]
	info := &relaycommon.TaskInfo{Code: 0}
	switch strings.ToLower(strings.TrimSpace(task.Status)) {
	case "submitted":
		info.Status = model.TaskStatusQueued
		info.Progress = "10%"
	case "processing":
		info.Status = model.TaskStatusInProgress
		info.Progress = "50%"
	case "succeeded":
		info.Status = model.TaskStatusSuccess
		info.Progress = "100%"
		for _, output := range task.Outputs {
			if strings.TrimSpace(output.URL) != "" {
				info.Url = output.URL
				break
			}
		}
	case "failed":
		info.Status = model.TaskStatusFailure
		info.Reason = task.Message
		info.Progress = "100%"
	default:
		info.Status = model.TaskStatusInProgress
		info.Progress = "30%"
	}
	return info, true, nil
}
