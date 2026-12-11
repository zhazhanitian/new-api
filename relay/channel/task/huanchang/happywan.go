package huanchang

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

// HappyWan 与万相 3.0 共用 /video/generation/tasks。
// 对外字段沿用现有视频接口：generate_audio、omni_reference_task_type、return_last_frame、output_format。
// 邀测期上游不接受 prompt_extend 和 seed，请求里有这两个字段时直接丢掉。
func isHappyWan(modelName string) bool {
	switch strings.TrimSpace(withoutHC(modelName)) {
	case "happywan", "happywan-prime":
		return true
	default:
		return false
	}
}

type happyWanRequest struct {
	Model      string              `json:"model"`
	Input      wanInput            `json:"input"`
	Parameters *happyWanParameters `json:"parameters,omitempty"`
}

type happyWanParameters struct {
	Resolution        string `json:"resolution,omitempty"`
	Ratio             string `json:"ratio,omitempty"`
	Duration          *int   `json:"duration,omitempty"`
	Audio             *bool  `json:"audio,omitempty"`
	ReferenceTaskType string `json:"reference_task_type,omitempty"`
	ReturnLastFrame   *bool  `json:"return_last_frame,omitempty"`
	OutputFormat      string `json:"output_format,omitempty"`
	Watermark         *bool  `json:"watermark,omitempty"`
}

func (a *TaskAdaptor) validateHappyWan(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) *dto.TaskError {
	if len(req.Images) == 0 && strings.TrimSpace(req.Image) != "" {
		req.Images = []string{req.Image}
	}
	relaycommon.NormalizeVideoResolutionRatio(&req)
	if _, err := buildHappyWanRequest(req, dashScopeModelOf(info, req)); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	info.Action = constant.TaskActionGenerate
	c.Set("task_request", req)
	return nil
}

func (a *TaskAdaptor) buildHappyWanBody(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (io.Reader, error) {
	modelName := dashScopeModelOf(info, req)
	body, err := buildHappyWanRequest(req, modelName)
	if err != nil {
		return nil, err
	}
	a.wanModel = modelName
	data, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	logger.LogInfo(c, fmt.Sprintf("[huanchang-happywan] submit request: body=%s", string(data)))
	return bytes.NewReader(data), nil
}

func buildHappyWanRequest(req relaycommon.TaskSubmitReq, modelName string) (*happyWanRequest, error) {
	media, err := wanMediaFromRequest(req, "HappyWan")
	if err != nil {
		return nil, err
	}
	prompt := strings.TrimSpace(req.Prompt)
	if len([]rune(prompt)) > 20000 {
		return nil, fmt.Errorf("HappyWan 提示词最长 20000 个字符")
	}
	if prompt == "" && len(media) == 0 {
		return nil, fmt.Errorf("HappyWan 至少要传 prompt，或一张图片、视频、音频")
	}
	taskType, err := happyWanTaskType(req.Metadata)
	if err != nil {
		return nil, err
	}
	if err := validateHappyWanMedia(media, taskType); err != nil {
		return nil, err
	}
	resolution, err := happyWanResolution(req.Resolution)
	if err != nil {
		return nil, err
	}
	ratio, err := happyWanRatio(req.Ratio, taskType)
	if err != nil {
		return nil, err
	}
	duration, hasDuration, err := happyWanDuration(req, taskType)
	if err != nil {
		return nil, err
	}
	format, err := happyWanOutputFormat(req.Metadata)
	if err != nil {
		return nil, err
	}

	body := &happyWanRequest{
		Model: modelName,
		Input: wanInput{Prompt: prompt, Media: media},
	}
	params := &happyWanParameters{ReferenceTaskType: taskType, OutputFormat: format}
	used := taskType != "" || format != ""
	if resolution != "" {
		params.Resolution = resolution
		used = true
	}
	if ratio != "" {
		params.Ratio = ratio
		used = true
	}
	if hasDuration {
		params.Duration = &duration
		used = true
	}
	if audio, ok := taskcommon.GenerateAudioEnabled(req.Metadata); ok {
		params.Audio = &audio
		used = true
	}
	if lastFrame, ok := metadataBool(req.Metadata, "return_last_frame"); ok {
		params.ReturnLastFrame = &lastFrame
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
	return body, nil
}

func happyWanTaskType(metadata map[string]interface{}) (string, error) {
	raw := strings.TrimSpace(metadataString(metadata, "omni_reference_task_type"))
	if raw == "" {
		return "", nil
	}
	taskType := strings.ToLower(raw)
	switch taskType {
	case "auto", "reference", "edit", "extend":
		return taskType, nil
	default:
		return "", fmt.Errorf("HappyWan 的 omni_reference_task_type 只能是 auto、reference、edit、extend")
	}
}

func validateHappyWanMedia(media []wanMedia, taskType string) error {
	counts := map[string]int{}
	hasFrame := false
	hasReference := false
	for _, item := range media {
		switch item.Type {
		case "file", "link":
			return fmt.Errorf("HappyWan 不支持文件或网页，请改用图片、视频或音频")
		case "first_frame", "last_frame":
			hasFrame = true
			counts[item.Type]++
		case "reference_image", "reference_video", "reference_audio":
			hasReference = true
			counts[item.Type]++
		default:
			return fmt.Errorf("HappyWan 不认识的素材类型 %s", item.Type)
		}
	}
	if hasFrame && hasReference {
		return fmt.Errorf("首帧或尾帧不能和参考素材同时使用")
	}
	if counts["first_frame"] > 1 || counts["last_frame"] > 1 {
		return fmt.Errorf("HappyWan 首帧和尾帧最多各 1 张")
	}
	if counts["reference_image"] > 50 {
		return fmt.Errorf("HappyWan 参考图最多 50 张")
	}
	if counts["reference_video"] > 10 || counts["reference_audio"] > 10 {
		return fmt.Errorf("HappyWan 参考视频和参考音频最多各 10 段")
	}
	if hasFrame && taskType != "" && taskType != "auto" {
		return fmt.Errorf("首帧或尾帧场景的 omni_reference_task_type 只能是 auto")
	}
	if (taskType == "edit" || taskType == "extend") && counts["reference_video"] == 0 {
		return fmt.Errorf("编辑或延长视频需要传入参考视频")
	}
	return nil
}

func happyWanResolution(resolution string) (string, error) {
	resolution = wanResolution(resolution)
	if resolution == "" {
		return "", nil
	}
	switch resolution {
	case "480P", "720P", "1080P":
		return resolution, nil
	default:
		return "", fmt.Errorf("HappyWan 分辨率只支持 480p、720p、1080p")
	}
}

func happyWanRatio(ratio, taskType string) (string, error) {
	ratio = strings.TrimSpace(ratio)
	if ratio == "" {
		return "", nil
	}
	canonical := ratio
	if strings.EqualFold(ratio, "adaptive") {
		canonical = "adaptive"
	}
	switch canonical {
	case "adaptive", "21:9", "16:9", "4:3", "1:1", "3:4", "9:16":
	default:
		return "", fmt.Errorf("HappyWan 不支持的宽高比 %s", ratio)
	}
	if (taskType == "edit" || taskType == "extend") && canonical != "adaptive" {
		return "", fmt.Errorf("编辑或延长视频时 ratio 只能是 adaptive")
	}
	return canonical, nil
}

func happyWanDuration(req relaycommon.TaskSubmitReq, taskType string) (int, bool, error) {
	duration, ok := wanDuration(req)
	if !ok {
		return 0, false, nil
	}
	if duration != -1 && (duration < 2 || duration > 45) {
		return 0, false, fmt.Errorf("HappyWan 时长只能是 2 到 45 秒，或 -1")
	}
	if taskType == "edit" && duration != -1 {
		return 0, false, fmt.Errorf("编辑视频时 duration 必须为 -1")
	}
	return duration, true, nil
}

func happyWanOutputFormat(metadata map[string]interface{}) (string, error) {
	format := strings.ToLower(strings.TrimSpace(metadataString(metadata, "output_format")))
	switch format {
	case "", "mp4", "mov":
		return format, nil
	default:
		return "", fmt.Errorf("HappyWan 的 output_format 只能是 mp4 或 mov")
	}
}

func metadataString(metadata map[string]interface{}, key string) string {
	if metadata == nil {
		return ""
	}
	value, ok := metadata[key].(string)
	if !ok {
		return ""
	}
	return value
}
