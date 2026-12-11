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

// hailuo-video-h3 就是 MiniMax-H3。对外沿用腾讯渠道已有的名字，欢畅上游只接受官方名 MiniMax-H3。
// 路径与万相同为 /video/generation/tasks，报文是官方 content 数组。查询结果是官方 task 对象。
func isMiniMaxH3(modelName string) bool {
	switch strings.TrimSpace(withoutHC(modelName)) {
	case "hailuo-video-h3", "MiniMax-H3":
		return true
	default:
		return false
	}
}

func miniMaxUpstreamModel(info *relaycommon.RelayInfo) string {
	if info == nil || info.ChannelMeta == nil {
		return ""
	}
	if isMiniMaxH3(info.UpstreamModelName) {
		return strings.TrimSpace(info.UpstreamModelName)
	}
	if isMiniMaxH3(info.OriginModelName) {
		return strings.TrimSpace(info.OriginModelName)
	}
	return ""
}

type miniMaxRequest struct {
	Model         string           `json:"model"`
	Content       []miniMaxContent `json:"content"`
	Resolution    string           `json:"resolution"`
	Duration      int              `json:"duration"`
	Ratio         string           `json:"ratio,omitempty"`
	AigcWatermark *bool            `json:"aigc_watermark,omitempty"`
}

type miniMaxContent struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	Role     string    `json:"role,omitempty"`
	ImageURL *mediaURL `json:"image_url,omitempty"`
	VideoURL *mediaURL `json:"video_url,omitempty"`
	AudioURL *mediaURL `json:"audio_url,omitempty"`
}

type mediaURL struct {
	URL string `json:"url"`
}

func (a *TaskAdaptor) validateMiniMax(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) *dto.TaskError {
	if len(req.Images) == 0 && strings.TrimSpace(req.Image) != "" {
		req.Images = []string{req.Image}
	}
	relaycommon.NormalizeVideoResolutionRatio(&req)
	if _, err := buildMiniMaxRequest(req, miniMaxModelOf(info, req)); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	info.Action = constant.TaskActionGenerate
	c.Set("task_request", req)
	return nil
}

func (a *TaskAdaptor) buildMiniMaxBody(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (io.Reader, error) {
	modelName := miniMaxModelOf(info, req)
	body, err := buildMiniMaxRequest(req, modelName)
	if err != nil {
		return nil, err
	}
	a.minimaxModel = modelName
	data, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	logger.LogInfo(c, fmt.Sprintf("[huanchang-minimax] submit request: body=%s", string(data)))
	return bytes.NewReader(data), nil
}

func miniMaxModelOf(info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) string {
	return "MiniMax-H3"
}

func buildMiniMaxRequest(req relaycommon.TaskSubmitReq, modelName string) (*miniMaxRequest, error) {
	modelName = "MiniMax-H3"
	texts, media, err := miniMaxContentFromRequest(req)
	if err != nil {
		return nil, err
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("hailuo-video-h3 需要 prompt")
	}
	if err := assignMiniMaxRoles(media); err != nil {
		return nil, err
	}
	resolution, err := miniMaxResolution(req.Resolution)
	if err != nil {
		return nil, err
	}
	duration, err := miniMaxDuration(req)
	if err != nil {
		return nil, err
	}
	ratio, err := miniMaxRatio(req.Ratio, miniMaxHasFrame(media))
	if err != nil {
		return nil, err
	}

	content := make([]miniMaxContent, 0, len(texts)+len(media))
	for _, text := range texts {
		content = append(content, miniMaxContent{Type: taskcommon.VideoContentText, Text: text})
	}
	for _, item := range media {
		part := miniMaxContent{Type: item.Type, Role: item.Role}
		switch item.Type {
		case taskcommon.VideoContentImage:
			part.ImageURL = &mediaURL{URL: item.URL}
		case taskcommon.VideoContentVideo:
			part.VideoURL = &mediaURL{URL: item.URL}
		case taskcommon.VideoContentAudio:
			part.AudioURL = &mediaURL{URL: item.URL}
		}
		content = append(content, part)
	}

	body := &miniMaxRequest{
		Model:      modelName,
		Content:    content,
		Resolution: resolution,
		Duration:   duration,
		Ratio:      ratio,
	}
	if watermark, ok := metadataBool(req.Metadata, "watermark"); ok {
		body.AigcWatermark = &watermark
	} else if req.Watermark != nil {
		body.AigcWatermark = req.Watermark
	}
	return body, nil
}

func miniMaxContentFromRequest(req relaycommon.TaskSubmitReq) ([]string, []taskcommon.VideoContentItem, error) {
	texts := make([]string, 0, 1)
	if prompt := strings.TrimSpace(req.Prompt); prompt != "" {
		texts = append(texts, prompt)
	}
	media := make([]taskcommon.VideoContentItem, 0)
	for _, item := range taskcommon.NormalizeVideoContent(req) {
		switch item.Type {
		case taskcommon.VideoContentText:
			if text := strings.TrimSpace(item.Text); text != "" {
				texts = append(texts, text)
			}
		case taskcommon.VideoContentImage, taskcommon.VideoContentVideo, taskcommon.VideoContentAudio:
			item.URL = strings.TrimSpace(item.URL)
			if item.URL == "" {
				continue
			}
			if err := rejectPortraitAsset(item.URL, "hailuo-video-h3"); err != nil {
				return nil, nil, err
			}
			item.Role = strings.TrimSpace(item.Role)
			media = append(media, item)
		case "", taskcommon.VideoContentDraft:
			if item.Type == taskcommon.VideoContentDraft {
				return nil, nil, fmt.Errorf("hailuo-video-h3 不支持草稿任务")
			}
		default:
			return nil, nil, fmt.Errorf("hailuo-video-h3 不支持的素材类型 %s", item.Type)
		}
	}
	return texts, media, nil
}

func assignMiniMaxRoles(media []taskcommon.VideoContentItem) error {
	hasRef := false
	for i := range media {
		item := &media[i]
		switch item.Type {
		case taskcommon.VideoContentImage:
			switch item.Role {
			case "", taskcommon.VideoRoleFirstFrame, taskcommon.VideoRoleLastFrame, taskcommon.VideoRoleReferenceImage:
			default:
				return fmt.Errorf("hailuo-video-h3 图片的 role 只能是 first_frame、last_frame、reference_image")
			}
			if item.Role == "" {
				item.Role = taskcommon.VideoRoleReferenceImage
			}
			if item.Role == taskcommon.VideoRoleReferenceImage {
				hasRef = true
			}
		case taskcommon.VideoContentVideo:
			if item.Role != "" && item.Role != taskcommon.VideoRoleReferenceVideo {
				return fmt.Errorf("hailuo-video-h3 视频的 role 只能是 reference_video")
			}
			item.Role = taskcommon.VideoRoleReferenceVideo
			hasRef = true
		case taskcommon.VideoContentAudio:
			if item.Role != "" && item.Role != taskcommon.VideoRoleReferenceAudio {
				return fmt.Errorf("hailuo-video-h3 音频的 role 只能是 reference_audio")
			}
			item.Role = taskcommon.VideoRoleReferenceAudio
			hasRef = true
		}
	}
	if miniMaxHasRole(media, taskcommon.VideoRoleLastFrame) && !miniMaxHasRole(media, taskcommon.VideoRoleFirstFrame) {
		return fmt.Errorf("尾帧需要和首帧一起传")
	}
	if miniMaxHasFrame(media) && hasRef {
		return fmt.Errorf("首帧或尾帧不能和参考素材同时使用")
	}
	if miniMaxRoleCount(media, taskcommon.VideoRoleFirstFrame) > 1 || miniMaxRoleCount(media, taskcommon.VideoRoleLastFrame) > 1 {
		return fmt.Errorf("hailuo-video-h3 首帧和尾帧最多各 1 张")
	}
	return nil
}

func miniMaxHasFrame(media []taskcommon.VideoContentItem) bool {
	return miniMaxHasRole(media, taskcommon.VideoRoleFirstFrame) || miniMaxHasRole(media, taskcommon.VideoRoleLastFrame)
}

func miniMaxHasRole(media []taskcommon.VideoContentItem, role string) bool {
	return miniMaxRoleCount(media, role) > 0
}

func miniMaxRoleCount(media []taskcommon.VideoContentItem, role string) int {
	count := 0
	for _, item := range media {
		if item.Role == role {
			count++
		}
	}
	return count
}

func miniMaxResolution(resolution string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(resolution)) {
	case "", "768", "768P":
		return "768P", nil
	case "1080", "1080P":
		return "1080P", nil
	case "2K":
		return "2K", nil
	case "4K":
		return "4K", nil
	default:
		return "", fmt.Errorf("hailuo-video-h3 分辨率只支持 768P、1080P、2K、4K")
	}
}

func miniMaxDuration(req relaycommon.TaskSubmitReq) (int, error) {
	duration, ok := wanDuration(req)
	if !ok {
		return 6, nil
	}
	if duration < 4 || duration > 15 {
		return 0, fmt.Errorf("hailuo-video-h3 时长只能是 4 到 15 秒")
	}
	return duration, nil
}

func miniMaxRatio(ratio string, hasFrame bool) (string, error) {
	ratio = strings.TrimSpace(ratio)
	if ratio == "" || hasFrame {
		return "", nil
	}
	switch ratio {
	case "21:9", "16:9", "4:3", "1:1", "3:4", "9:16":
		return ratio, nil
	default:
		return "", fmt.Errorf("hailuo-video-h3 不支持的宽高比 %s", ratio)
	}
}

func (a *TaskAdaptor) doMiniMaxResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (string, []byte, *dto.TaskError) {
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusInternalServerError)
	}
	_ = resp.Body.Close()
	logger.LogInfo(c, fmt.Sprintf("[huanchang-minimax] submit response: status=%d body=%s", resp.StatusCode, string(responseBody)))

	taskID := miniMaxCreatedTaskID(responseBody)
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

func miniMaxCreatedTaskID(body []byte) string {
	var payload struct {
		TaskID string `json:"task_id"`
		ID     string `json:"id"`
		Task   struct {
			ID string `json:"id"`
		} `json:"task"`
	}
	if err := common.Unmarshal(body, &payload); err != nil {
		return ""
	}
	if payload.TaskID != "" {
		return payload.TaskID
	}
	if payload.ID != "" {
		return payload.ID
	}
	return payload.Task.ID
}

func parseMiniMaxQuery(body []byte) (*relaycommon.TaskInfo, bool, error) {
	var envelope struct {
		Task *struct {
			Status  string `json:"status"`
			Content struct {
				URL string `json:"url"`
			} `json:"content"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		} `json:"task"`
	}
	if err := common.Unmarshal(body, &envelope); err != nil || envelope.Task == nil || strings.TrimSpace(envelope.Task.Status) == "" {
		return nil, false, err
	}
	task := envelope.Task
	info := &relaycommon.TaskInfo{Code: 0}
	switch strings.ToLower(strings.TrimSpace(task.Status)) {
	case "queued":
		info.Status = model.TaskStatusQueued
		info.Progress = "10%"
	case "running":
		info.Status = model.TaskStatusInProgress
		info.Progress = "50%"
	case "succeeded":
		info.Status = model.TaskStatusSuccess
		info.Url = task.Content.URL
		info.Progress = "100%"
	case "failed", "cancelled":
		info.Status = model.TaskStatusFailure
		info.Reason = task.Error.Message
		info.Progress = "100%"
	default:
		info.Status = model.TaskStatusInProgress
		info.Progress = "30%"
	}
	return info, true, nil
}
