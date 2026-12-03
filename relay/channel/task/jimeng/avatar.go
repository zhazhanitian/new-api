package jimeng

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/sjson"
)

const (
	ModelOmniHuman  = "jimeng-omnihuman-2.0"
	ModelDreamActor = "jimeng-dreamactor-2.0"

	reqKeyOmniHuman     = "realman_avatar_picture_omni20_cvtob"
	reqKeyDreamActor    = "jimeng_dreamactor_m20_gen_video"
	defaultJimengReqKey = "jimeng_vgfm_t2v_l20"

	omniMaxAudioSeconds  = 300
	actorMaxVideoSeconds = 30
	mediaDownloadLimit   = 100 << 20
)

var errUnreadableWebM = errors.New("unreadable webm")

type avatarPayload struct {
	ReqKey                     string   `json:"req_key"`
	ImageUrls                  []string `json:"image_urls,omitempty"`
	AudioURL                   string   `json:"audio_url,omitempty"`
	VideoURL                   string   `json:"video_url,omitempty"`
	Prompt                     string   `json:"prompt,omitempty"`
	EnableWatermark            *bool    `json:"enable_watermark,omitempty"`
	CutResultFirstSecondSwitch *bool    `json:"cut_result_first_second_switch,omitempty"`
}

type avatarContentItem struct {
	Type     string       `json:"type"`
	ImageURL *avatarMedia `json:"image_url"`
	AudioURL *avatarMedia `json:"audio_url"`
	VideoURL *avatarMedia `json:"video_url"`
}

type avatarMedia struct {
	URL string `json:"url"`
}

type avatarRespData struct {
	VideoMeta struct {
		Duration float64 `json:"Duration"`
	} `json:"video_meta"`
}

var probeMediaDuration = probeMediaDurationHTTP

func isAvatarModel(name string) bool {
	switch strings.TrimSpace(name) {
	case ModelOmniHuman, ModelDreamActor, reqKeyOmniHuman, reqKeyDreamActor:
		return true
	default:
		return false
	}
}

func avatarReqKey(name string) (string, bool) {
	switch strings.TrimSpace(name) {
	case ModelOmniHuman, reqKeyOmniHuman:
		return reqKeyOmniHuman, true
	case ModelDreamActor, reqKeyDreamActor:
		return reqKeyDreamActor, true
	default:
		return "", false
	}
}

func fetchReqKey(body map[string]any) string {
	key, _ := body["req_key"].(string)
	key = strings.TrimSpace(key)
	if key == reqKeyOmniHuman || key == reqKeyDreamActor {
		return key
	}
	return defaultJimengReqKey
}

func validateAvatarRequest(c *gin.Context, info *relaycommon.RelayInfo) *dto.TaskError {
	if info == nil {
		return service.TaskErrorWrapperLocal(fmt.Errorf("relay info is required"), "invalid_request", http.StatusBadRequest)
	}
	req, err := avatarTaskRequest(c)
	if err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	modelName := avatarModelName(info, &req)
	if _, ok := avatarReqKey(modelName); !ok {
		return service.TaskErrorWrapperLocal(fmt.Errorf("unsupported model"), "invalid_request", http.StatusBadRequest)
	}
	seconds, err := prepareAvatarDuration(c.Request.Context(), modelName, &req)
	if err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	if err := setAvatarBillingDuration(c, info, seconds); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	if info.TaskRelayInfo == nil {
		info.TaskRelayInfo = &relaycommon.TaskRelayInfo{}
	}
	info.Action = constant.TaskActionGenerate
	if info.OriginModelName == "" {
		info.OriginModelName = modelName
	}
	c.Set("task_request", req)
	return nil
}

func avatarTaskRequest(c *gin.Context) (relaycommon.TaskSubmitReq, error) {
	if _, exists := c.Get("task_request"); exists {
		return relaycommon.GetTaskRequest(c)
	}
	var req relaycommon.TaskSubmitReq
	if err := common.UnmarshalBodyReusable(c, &req); err != nil {
		return relaycommon.TaskSubmitReq{}, err
	}
	return req, nil
}

func avatarModelName(info *relaycommon.RelayInfo, req *relaycommon.TaskSubmitReq) string {
	if info != nil && strings.TrimSpace(info.OriginModelName) != "" {
		return strings.TrimSpace(info.OriginModelName)
	}
	if req != nil {
		return strings.TrimSpace(req.Model)
	}
	return ""
}

func (a *TaskAdaptor) avatarRequestPayload(req *relaycommon.TaskSubmitReq, info *relaycommon.RelayInfo) (any, bool, error) {
	modelName := ""
	if info != nil {
		modelName = firstNonEmpty(info.OriginModelName, channelUpstreamModel(info))
	}
	if req != nil && modelName == "" {
		modelName = req.Model
	}
	if info != nil && !isAvatarModel(modelName) && isAvatarModel(channelUpstreamModel(info)) {
		modelName = channelUpstreamModel(info)
	}
	reqKey, ok := avatarReqKey(modelName)
	if !ok {
		return nil, false, nil
	}
	payload, err := buildAvatarPayload(modelName, req)
	if err != nil {
		return nil, true, err
	}
	payload.ReqKey = reqKey
	if info != nil {
		if info.ChannelMeta == nil {
			info.ChannelMeta = &relaycommon.ChannelMeta{}
		}
		info.UpstreamModelName = reqKey
	}
	return payload, true, nil
}

func buildAvatarPayload(modelName string, req *relaycommon.TaskSubmitReq) (*avatarPayload, error) {
	reqKey, ok := avatarReqKey(modelName)
	if !ok {
		return nil, fmt.Errorf("unsupported model")
	}
	images, audioURL, videoURL, err := avatarContentURLs(req)
	if err != nil {
		return nil, err
	}
	if err := requireAvatarContent(modelName, images, audioURL, videoURL); err != nil {
		return nil, err
	}
	payload := &avatarPayload{
		ReqKey:    reqKey,
		ImageUrls: images,
	}
	switch reqKey {
	case reqKeyOmniHuman:
		payload.AudioURL = audioURL
		if req != nil {
			payload.Prompt = strings.TrimSpace(req.Prompt)
			payload.EnableWatermark = req.Watermark
		}
	case reqKeyDreamActor:
		payload.VideoURL = videoURL
		if req != nil {
			payload.CutResultFirstSecondSwitch = metadataBoolPtr(req.Metadata, "cut_first_second")
		}
	}
	return payload, nil
}

func prepareAvatarDuration(ctx context.Context, modelName string, req *relaycommon.TaskSubmitReq) (float64, error) {
	images, audioURL, videoURL, err := avatarContentURLs(req)
	if err != nil {
		return 0, err
	}
	if err := requireAvatarContent(modelName, images, audioURL, videoURL); err != nil {
		return 0, err
	}
	mediaURL := audioURL
	if avatarReqKeyOf(modelName) == reqKeyDreamActor {
		mediaURL = videoURL
	}
	return resolveAvatarDuration(ctx, modelName, mediaURL)
}

func avatarReqKeyOf(modelName string) string {
	key, _ := avatarReqKey(modelName)
	return key
}

func requireAvatarContent(modelName string, images []string, audioURL, videoURL string) error {
	switch avatarReqKeyOf(modelName) {
	case reqKeyOmniHuman:
		if len(images) != 1 || audioURL == "" {
			return fmt.Errorf("jimeng-omnihuman-2.0 requires one image_url and one audio_url")
		}
	case reqKeyDreamActor:
		if len(images) != 1 || videoURL == "" {
			return fmt.Errorf("jimeng-dreamactor-2.0 requires one image_url and one video_url")
		}
	default:
		return fmt.Errorf("unsupported model")
	}
	return nil
}

func avatarContentURLs(req *relaycommon.TaskSubmitReq) (images []string, audioURL, videoURL string, err error) {
	if req == nil || req.Metadata == nil {
		return nil, "", "", nil
	}
	raw, ok := req.Metadata["content"]
	if !ok || raw == nil {
		return nil, "", "", nil
	}
	encoded, err := common.Marshal(raw)
	if err != nil {
		return nil, "", "", fmt.Errorf("invalid metadata.content")
	}
	var rows []avatarContentItem
	if err := common.Unmarshal(encoded, &rows); err != nil {
		return nil, "", "", fmt.Errorf("invalid metadata.content")
	}
	var audios []string
	var videos []string
	for _, row := range rows {
		switch strings.TrimSpace(row.Type) {
		case "image_url":
			if u := mediaURL(row.ImageURL); u != "" {
				images = append(images, u)
			}
		case "audio_url":
			if u := mediaURL(row.AudioURL); u != "" {
				audios = append(audios, u)
			}
		case "video_url":
			if u := mediaURL(row.VideoURL); u != "" {
				videos = append(videos, u)
			}
		}
	}
	if len(audios) > 1 || len(videos) > 1 {
		return nil, "", "", fmt.Errorf("metadata.content has more than one audio or video")
	}
	if len(audios) == 1 {
		audioURL = audios[0]
	}
	if len(videos) == 1 {
		videoURL = videos[0]
	}
	return images, audioURL, videoURL, nil
}

func mediaURL(media *avatarMedia) string {
	if media == nil {
		return ""
	}
	return strings.TrimSpace(media.URL)
}

func metadataBoolPtr(metadata map[string]interface{}, key string) *bool {
	if metadata == nil {
		return nil
	}
	value, ok := metadata[key]
	if !ok || value == nil {
		return nil
	}
	b, ok := value.(bool)
	if !ok {
		return nil
	}
	return &b
}

func resolveAvatarDuration(ctx context.Context, modelName, mediaURL string) (float64, error) {
	ext := mediaExt(mediaURL)
	seconds, err := probeMediaDuration(ctx, mediaURL)
	if err != nil || seconds <= 0 {
		if avatarReqKeyOf(modelName) == reqKeyDreamActor && (ext == ".webm" || errors.Is(err, errUnreadableWebM)) {
			return actorMaxVideoSeconds, nil
		}
		common.SysLog(fmt.Sprintf("jimeng media duration: model=%s ext=%s err=%v", modelName, ext, err))
		return 0, fmt.Errorf("failed to read media duration")
	}
	switch avatarReqKeyOf(modelName) {
	case reqKeyOmniHuman:
		if seconds >= omniMaxAudioSeconds {
			return 0, fmt.Errorf("audio duration must be shorter than 300 seconds")
		}
	case reqKeyDreamActor:
		if seconds > actorMaxVideoSeconds {
			return 0, fmt.Errorf("video duration must not exceed 30 seconds")
		}
	}
	return seconds, nil
}

func setAvatarBillingDuration(c *gin.Context, info *relaycommon.RelayInfo, seconds float64) error {
	info.BilledDurationSec = seconds
	body := []byte("{}")
	if storage, err := common.GetBodyStorage(c); err == nil && storage != nil {
		if raw, readErr := storage.Bytes(); readErr == nil && len(raw) > 0 {
			body = raw
		}
	}
	patched, err := sjson.SetBytes(body, "duration", seconds)
	if err != nil {
		return fmt.Errorf("failed to set billing duration")
	}
	info.BillingRequestInput = &billingexpr.RequestInput{Body: patched}
	return nil
}

func probeMediaDurationHTTP(ctx context.Context, rawURL string) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("media download status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, mediaDownloadLimit+1))
	if err != nil {
		return 0, err
	}
	if len(data) > mediaDownloadLimit {
		return 0, fmt.Errorf("media file is too large")
	}
	ext := resolveMediaExt(rawURL, resp.Header, data)
	if ext == "" {
		return 0, fmt.Errorf("unrecognized media format")
	}
	seconds, err := common.GetAudioDuration(ctx, bytes.NewReader(data), ext)
	if ext == ".webm" && (err != nil || seconds <= 0) {
		return 0, errUnreadableWebM
	}
	return seconds, err
}

func resolveMediaExt(rawURL string, header http.Header, data []byte) string {
	if ext := mediaExt(rawURL); knownMediaExt(ext) {
		return ext
	}
	if ext := extFromDisposition(header.Get("Content-Disposition")); knownMediaExt(ext) {
		return ext
	}
	if ext := extFromContentType(header.Get("Content-Type")); ext != "" {
		return ext
	}
	return sniffMediaExt(data)
}

func knownMediaExt(ext string) bool {
	switch ext {
	case ".mp3", ".wav", ".flac", ".m4a", ".mp4", ".mov", ".ogg", ".oga", ".opus", ".aiff", ".aif", ".aifc", ".webm", ".aac":
		return true
	default:
		return false
	}
}

func extFromDisposition(value string) string {
	_, params, err := mime.ParseMediaType(value)
	if err != nil {
		return ""
	}
	name := params["filename"]
	if name == "" {
		return ""
	}
	return strings.ToLower(path.Ext(name))
}

func extFromContentType(value string) string {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		mediaType = strings.TrimSpace(strings.Split(value, ";")[0])
	}
	switch strings.ToLower(mediaType) {
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/wav", "audio/x-wav", "audio/wave", "audio/vnd.wave":
		return ".wav"
	case "audio/flac", "audio/x-flac":
		return ".flac"
	case "audio/mp4", "audio/m4a", "audio/x-m4a", "video/mp4", "application/mp4":
		return ".mp4"
	case "video/quicktime":
		return ".mov"
	case "audio/ogg", "application/ogg", "audio/opus":
		return ".ogg"
	case "audio/webm", "video/webm":
		return ".webm"
	case "audio/aac", "audio/aacp", "audio/x-aac":
		return ".aac"
	case "audio/aiff", "audio/x-aiff":
		return ".aiff"
	default:
		return ""
	}
}

func sniffMediaExt(data []byte) string {
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return ".wav"
	}
	if len(data) >= 12 && string(data[0:4]) == "FORM" && (string(data[8:12]) == "AIFF" || string(data[8:12]) == "AIFC") {
		return ".aiff"
	}
	if len(data) >= 4 && string(data[0:4]) == "fLaC" {
		return ".flac"
	}
	if len(data) >= 4 && string(data[0:4]) == "OggS" {
		return ".ogg"
	}
	if len(data) >= 3 && string(data[0:3]) == "ID3" {
		return ".mp3"
	}
	if len(data) >= 8 && string(data[4:8]) == "ftyp" {
		return ".mp4"
	}
	if len(data) >= 4 && data[0] == 0x1A && data[1] == 0x45 && data[2] == 0xDF && data[3] == 0xA3 {
		return ".webm"
	}
	if len(data) >= 2 && data[0] == 0xFF && data[1]&0xF6 == 0xF0 {
		return ".aac"
	}
	if len(data) >= 2 && data[0] == 0xFF && data[1]&0xE0 == 0xE0 {
		return ".mp3"
	}
	return ""
}

func mediaExt(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	filePath := strings.TrimSpace(rawURL)
	if err == nil && parsed.Path != "" {
		filePath = parsed.Path
	}
	return strings.ToLower(path.Ext(filePath))
}

func adjustAvatarBilling(task *model.Task, taskResult *relaycommon.TaskInfo) int {
	if task == nil || task.PrivateData.BillingContext == nil {
		return 0
	}
	modelName := strings.TrimSpace(task.Properties.OriginModelName)
	if modelName == "" {
		modelName = strings.TrimSpace(task.PrivateData.BillingContext.OriginModelName)
	}
	if !isAvatarModel(modelName) {
		return 0
	}
	billed := task.PrivateData.BillingContext.BilledDurationSec
	if billed <= 0 || task.Quota <= 0 {
		return 0
	}
	actual := avatarActualDuration(modelName, task.Data, taskResult)
	if actual <= 0 {
		return 0
	}
	finalQuota := int(float64(task.Quota) * actual / billed)
	if finalQuota <= 0 {
		return 0
	}
	return finalQuota
}

func avatarActualDuration(modelName string, data []byte, taskResult *relaycommon.TaskInfo) float64 {
	var res responseTask
	if len(data) > 0 {
		_ = common.Unmarshal(data, &res)
	}
	if seconds := durationFromRespData(res.Data.RespData); seconds > 0 {
		return seconds
	}
	if avatarReqKeyOf(modelName) != reqKeyDreamActor {
		return 0
	}
	videoURL := strings.TrimSpace(res.Data.VideoUrl)
	if videoURL == "" && taskResult != nil {
		videoURL = strings.TrimSpace(taskResult.Url)
	}
	if videoURL == "" {
		return 0
	}
	seconds, err := probeMediaDuration(context.Background(), videoURL)
	if err != nil || seconds <= 0 {
		common.SysLog(fmt.Sprintf("jimeng result video duration: err=%v", err))
		return 0
	}
	return seconds
}

func durationFromRespData(raw string) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	var parsed avatarRespData
	if err := common.Unmarshal([]byte(raw), &parsed); err != nil {
		return 0
	}
	return parsed.VideoMeta.Duration
}

func channelUpstreamModel(info *relaycommon.RelayInfo) string {
	if info == nil || info.ChannelMeta == nil {
		return ""
	}
	return info.UpstreamModelName
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
