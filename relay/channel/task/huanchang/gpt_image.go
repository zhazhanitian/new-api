package huanchang

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

const gptImageTaskPath = "/image/generation/tasks"

const (
	gptImageMinPixels = 655360
	gptImageMaxPixels = 8294400
	gptImageMaxEdge   = 3840
)

// 长边贴近这一档。4K 不能用 4096，单边上限是 3840。
var gptImageLongEdge = map[string]int{
	"1K": 1024,
	"2K": 2048,
	"4K": 3840,
}

func gptImageUpstreamID(name string) string {
	name = strings.TrimSpace(name)
	if strings.HasSuffix(name, hcSuffix) {
		name = strings.TrimSuffix(name, hcSuffix)
	}
	if strings.HasPrefix(name, "OG-image-") {
		name = "gpt-image-" + strings.TrimPrefix(name, "OG-image-")
	}
	switch name {
	case "gpt-image-2.5-flare", "gpt-image-2.5-sunburst", "gpt-image-2.6-flare", "gpt-image-2.6-sunburst":
		return name
	default:
		return ""
	}
}

func gptImageIDFromInfo(info *relaycommon.RelayInfo) string {
	if info == nil {
		return ""
	}
	if id := gptImageUpstreamID(info.UpstreamModelName); id != "" {
		return id
	}
	return gptImageUpstreamID(info.OriginModelName)
}

func (a *TaskAdaptor) validateGptImage(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) *dto.TaskError {
	if strings.TrimSpace(req.Prompt) == "" {
		return service.TaskErrorWrapperLocal(fmt.Errorf("prompt is required"), "invalid_request", http.StatusBadRequest)
	}
	modelName := gptImageUpstreamID(req.Model)
	if modelName == "" {
		modelName = gptImageUpstreamID(c.GetString("original_model"))
	}
	if modelName == "" {
		modelName = gptImageIDFromInfo(info)
	}
	if err := validateGptImageExtras(modelName, req); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	info.Action = constant.TaskActionImageGenerate
	info.AllowCompleteAdjustment = true
	c.Set("task_request", req)
	return nil
}

func validateGptImageExtras(modelName string, req relaycommon.TaskSubmitReq) error {
	format := strings.ToLower(strings.TrimSpace(req.OutputFormat))
	if bg := metaString(req.Metadata, "background"); strings.EqualFold(bg, "transparent") && format != "png" && format != "webp" {
		return fmt.Errorf("transparent background requires output_format png or webp")
	}
	if mod := metaString(req.Metadata, "moderation"); mod != "" && mod != "low" && mod != "auto" {
		return fmt.Errorf("moderation must be low or auto")
	}
	mask := metaString(req.Metadata, "mask_url")
	markup := metaString(req.Metadata, "markup_url")
	if mask != "" && len(req.Images) == 0 && strings.TrimSpace(req.Image) == "" {
		return fmt.Errorf("mask_url requires a reference image")
	}
	if markup != "" && !strings.Contains(modelName, "image-2.6") {
		return fmt.Errorf("markup_url is only supported by gpt-image-2.6")
	}
	if markup != "" && mask != "" {
		return fmt.Errorf("markup_url and mask_url cannot be used together")
	}
	if req.OutputCompression > 0 && format != "jpeg" && format != "webp" {
		return fmt.Errorf("output_compression requires output_format jpeg or webp")
	}
	return nil
}

type gptImageRequest struct {
	Model             string `json:"model"`
	Prompt            string `json:"prompt"`
	Size              string `json:"size,omitempty"`
	Quality           string `json:"quality,omitempty"`
	N                 int    `json:"n,omitempty"`
	Background        string `json:"background,omitempty"`
	OutputFormat      string `json:"output_format,omitempty"`
	OutputCompression int    `json:"output_compression,omitempty"`
	Image             any    `json:"image,omitempty"`
	Moderation        string `json:"moderation,omitempty"`
	Mask              string `json:"mask,omitempty"`
	Markup            string `json:"markup,omitempty"`
}

func (a *TaskAdaptor) buildGptImageBody(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (io.Reader, error) {
	modelName := gptImageIDFromInfo(info)
	if modelName == "" {
		modelName = gptImageUpstreamID(req.Model)
	}
	if modelName == "" {
		return nil, fmt.Errorf("unknown gpt image model")
	}
	body, err := buildGptImageRequest(modelName, req)
	if err != nil {
		return nil, err
	}
	a.gptImageModel = modelName
	data, err := common.Marshal(body)
	if err != nil {
		return nil, err
	}
	logger.LogInfo(c, fmt.Sprintf("[huanchang-image] submit request: body=%s", string(data)))
	return bytes.NewReader(data), nil
}

func buildGptImageRequest(modelName string, req relaycommon.TaskSubmitReq) (*gptImageRequest, error) {
	quality := strings.TrimSpace(req.Quality)
	if quality == "" {
		quality = relaycommon.ImageUpstreamDefaultQuality(modelName)
	}
	size := strings.TrimSpace(req.Size)
	if size == "" {
		resolution := req.Resolution
		if strings.TrimSpace(resolution) == "" {
			resolution = "1K"
		}
		ratio := req.Ratio
		if strings.TrimSpace(ratio) == "" {
			ratio = "1:1"
		}
		var err error
		size, err = gptImagePixelSize(resolution, ratio)
		if err != nil {
			return nil, err
		}
	}
	images := append([]string(nil), req.Images...)
	if len(images) == 0 && strings.TrimSpace(req.Image) != "" {
		images = []string{strings.TrimSpace(req.Image)}
	}
	if len(images) > 15 {
		common.SysLog(fmt.Sprintf("欢畅 %s: 参考图数量 %d 超出上限 15，已截断", modelName, len(images)))
		images = images[:15]
	}
	body := &gptImageRequest{
		Model:             modelName,
		Prompt:            req.Prompt,
		Size:              size,
		Quality:           quality,
		N:                 req.N,
		Background:        metaString(req.Metadata, "background"),
		OutputFormat:      req.OutputFormat,
		OutputCompression: req.OutputCompression,
		Moderation:        metaString(req.Metadata, "moderation"),
		Mask:              metaString(req.Metadata, "mask_url"),
		Markup:            metaString(req.Metadata, "markup_url"),
	}
	switch len(images) {
	case 0:
	case 1:
		body.Image = images[0]
	default:
		body.Image = images
	}
	return body, nil
}

// gptImagePixelSize 把分辨率和宽高比换成欢畅要的宽x高。
// 先找比例误差最小、再让长边最接近 1K=1024、2K=2048、4K=3840 的一组。
// 宽高都是 16 的倍数，总像素落在 655,360–8,294,400，单边不超过 3840，长短边不超过 3。
func gptImagePixelSize(resolution, ratio string) (string, error) {
	if strings.TrimSpace(resolution) == "" {
		resolution = "1K"
	}
	if strings.TrimSpace(ratio) == "" {
		ratio = "1:1"
	}
	target, ok := gptImageLongEdge[strings.ToUpper(strings.TrimSpace(resolution))]
	if !ok {
		return "", fmt.Errorf("resolution %q is not supported", resolution)
	}
	rw, rh, ok := parseImageRatio(ratio)
	if !ok {
		return "", fmt.Errorf("ratio %q is not supported", ratio)
	}
	bestW, bestH := 0, 0
	bestAspect := math.MaxInt
	bestLong := math.MaxInt
	for edge := 16; edge <= gptImageMaxEdge; edge += 16 {
		w, h := edge, edge
		if rw >= rh {
			h = roundTo16(float64(edge) * float64(rh) / float64(rw))
		} else {
			w = roundTo16(float64(edge) * float64(rw) / float64(rh))
		}
		if rw >= rh {
			w = edge
		} else {
			h = edge
		}
		if w < 16 || h < 16 || w > gptImageMaxEdge || h > gptImageMaxEdge {
			continue
		}
		pixels := w * h
		if pixels < gptImageMinPixels || pixels > gptImageMaxPixels {
			continue
		}
		long, short := w, h
		if h > w {
			long, short = h, w
		}
		if float64(long)/float64(short) > 3+1e-6 {
			continue
		}
		aspectErr := absInt(w*rh - h*rw)
		longErr := absInt(long - target)
		if aspectErr < bestAspect || (aspectErr == bestAspect && longErr < bestLong) {
			bestAspect = aspectErr
			bestLong = longErr
			bestW, bestH = w, h
		}
	}
	if bestW == 0 {
		return "", fmt.Errorf("cannot map %s %s to a pixel size", resolution, ratio)
	}
	return fmt.Sprintf("%dx%d", bestW, bestH), nil
}

func parseImageRatio(ratio string) (int, int, bool) {
	parts := strings.Split(strings.TrimSpace(ratio), ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	w, errW := parsePositiveInt(parts[0])
	h, errH := parsePositiveInt(parts[1])
	if errW != nil || errH != nil {
		return 0, 0, false
	}
	return w, h, true
}

func parsePositiveInt(value string) (int, error) {
	n := 0
	if value == "" {
		return 0, fmt.Errorf("empty")
	}
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("not a number")
		}
		n = n*10 + int(ch-'0')
	}
	if n <= 0 {
		return 0, fmt.Errorf("not positive")
	}
	return n, nil
}

func roundTo16(value float64) int {
	if value <= 0 {
		return 0
	}
	return int(math.Round(value/16)) * 16
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func metaString(meta map[string]interface{}, key string) string {
	if meta == nil {
		return ""
	}
	value, ok := meta[key]
	if !ok || value == nil {
		return ""
	}
	text, ok := value.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(text)
}

func (a *TaskAdaptor) doGptImageResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (string, []byte, *dto.TaskError) {
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, service.TaskErrorWrapper(err, "read_response_body_failed", http.StatusInternalServerError)
	}
	_ = resp.Body.Close()
	logger.LogInfo(c, fmt.Sprintf("[huanchang-image] submit response: status=%d body=%s", resp.StatusCode, string(responseBody)))
	taskID, err := gptImageSubmitID(responseBody)
	if err != nil {
		return "", nil, service.TaskErrorWrapperLocal(err, "task_submit_failed", http.StatusBadRequest)
	}
	return taskID, responseBody, nil
}

func gptImageSubmitID(body []byte) (string, error) {
	var envelope struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data *struct {
			TaskID string `json:"taskId"`
		} `json:"data"`
	}
	if err := common.Unmarshal(body, &envelope); err != nil {
		return "", err
	}
	if envelope.Code != 0 && envelope.Code != http.StatusOK {
		msg := strings.TrimSpace(envelope.Msg)
		if msg == "" {
			msg = fmt.Sprintf("upstream returned code %d", envelope.Code)
		}
		return "", fmt.Errorf("%s", msg)
	}
	if envelope.Data == nil || strings.TrimSpace(envelope.Data.TaskID) == "" {
		return "", fmt.Errorf("upstream returned empty taskId")
	}
	return strings.TrimSpace(envelope.Data.TaskID), nil
}

func parseGptImageQuery(body []byte) (*relaycommon.TaskInfo, bool, error) {
	var envelope struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data *struct {
			TaskID     string          `json:"taskId"`
			Status     string          `json:"status"`
			FailReason string          `json:"failReason"`
			Error      string          `json:"error"`
			Images     json.RawMessage `json:"images"`
			ImageURL   string          `json:"imageUrl"`
			ResultURL  string          `json:"resultUrl"`
			Usage      json.RawMessage `json:"usage"`
		} `json:"data"`
	}
	if err := common.Unmarshal(body, &envelope); err != nil || envelope.Data == nil || strings.TrimSpace(envelope.Data.TaskID) == "" {
		return nil, false, nil
	}
	data := envelope.Data
	// 万相查询也有 taskId。只认图片自己的状态，以及带 images 的结果，避免把视频查询抢走。
	status := strings.ToLower(strings.TrimSpace(data.Status))
	imagesPresent := len(data.Images) > 0 && string(data.Images) != "null"
	switch status {
	case "queued", "succeeded", "completed", "processing", "submitted":
	default:
		if !imagesPresent {
			return nil, false, nil
		}
	}
	info := &relaycommon.TaskInfo{Code: 0, TaskID: strings.TrimSpace(data.TaskID)}
	switch strings.ToLower(strings.TrimSpace(data.Status)) {
	case "queued", "pending", "submitted":
		info.Status = model.TaskStatusQueued
		info.Progress = "10%"
	case "running", "processing":
		info.Status = model.TaskStatusInProgress
		info.Progress = "50%"
	case "succeeded", "success", "completed":
		info.Status = model.TaskStatusSuccess
		info.Progress = "100%"
		info.Urls = gptImageResultURLs(data.Images, data.ImageURL, data.ResultURL)
		if len(info.Urls) > 0 {
			info.Url = info.Urls[0]
		}
		info.ActualImages = len(info.Urls)
		if usage := gptImageTokenUsage(data.Usage); usage != nil {
			info.TokenUsage = usage
			info.TotalTokens = usage.TextInputTokens + usage.CachedTextInputTokens + usage.ImageInputTokens + usage.CachedImageInputTokens + usage.ImageOutputTokens
		}
	case "failed", "cancelled", "canceled":
		info.Status = model.TaskStatusFailure
		info.Progress = "100%"
		info.Reason = firstNonEmpty(data.FailReason, data.Error, envelope.Msg)
	default:
		info.Status = model.TaskStatusInProgress
		info.Progress = "30%"
	}
	if envelope.Code != 0 && envelope.Code != http.StatusOK && info.Status != model.TaskStatusFailure {
		info.Status = model.TaskStatusFailure
		info.Progress = "100%"
		info.Reason = firstNonEmpty(envelope.Msg, info.Reason)
	}
	return info, true, nil
}

func gptImageResultURLs(raw json.RawMessage, singles ...string) []string {
	var urls []string
	for _, item := range singles {
		if strings.TrimSpace(item) != "" {
			urls = append(urls, strings.TrimSpace(item))
		}
	}
	if len(raw) == 0 {
		return urls
	}
	var list []json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		var one string
		if json.Unmarshal(raw, &one) == nil && strings.TrimSpace(one) != "" {
			return append(urls, strings.TrimSpace(one))
		}
		return urls
	}
	for _, item := range list {
		var text string
		if json.Unmarshal(item, &text) == nil && strings.TrimSpace(text) != "" {
			urls = append(urls, strings.TrimSpace(text))
			continue
		}
		var obj struct {
			URL string `json:"url"`
		}
		if json.Unmarshal(item, &obj) == nil && strings.TrimSpace(obj.URL) != "" {
			urls = append(urls, strings.TrimSpace(obj.URL))
		}
	}
	return urls
}

func gptImageTokenUsage(raw json.RawMessage) *relaycommon.TaskTokenUsage {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var usage map[string]json.RawMessage
	if err := json.Unmarshal(raw, &usage); err != nil {
		return nil
	}
	input := jsonInt(usage, "input_tokens", "inputTokens")
	output := jsonInt(usage, "output_tokens", "outputTokens")
	inDetails := jsonObject(usage, "input_tokens_details", "inputTokensDetails")
	outDetails := jsonObject(usage, "output_tokens_details", "outputTokensDetails")
	text := jsonInt(inDetails, "text_tokens", "textTokens")
	image := jsonInt(inDetails, "image_tokens", "imageTokens")
	cachedText := jsonInt(inDetails, "cached_tokens", "cachedTokens")
	cachedImage := jsonInt(inDetails, "cached_image_tokens", "cachedImageTokens")
	outputImage := jsonInt(outDetails, "image_tokens", "imageTokens")
	outputText := jsonInt(outDetails, "text_tokens", "textTokens")
	if text == 0 && image == 0 && input > 0 {
		text = input
	}
	return splitGptImageTokens(text, cachedText, image, cachedImage, outputImage, outputText, output)
}

func splitGptImageTokens(text, cachedText, image, cachedImage, outputImage, outputText, outputTokens int) *relaycommon.TaskTokenUsage {
	if cachedImage < 0 {
		cachedImage = 0
	}
	if cachedImage > image {
		cachedImage = image
	}
	if cachedText < 0 {
		cachedText = 0
	}
	if cachedText > text {
		cachedText = text
	}
	if outputImage == 0 && outputText == 0 {
		outputImage = outputTokens
	} else {
		outputImage += outputText
	}
	usage := &relaycommon.TaskTokenUsage{
		TextInputTokens:        text - cachedText,
		CachedTextInputTokens:  cachedText,
		ImageInputTokens:       image - cachedImage,
		CachedImageInputTokens: cachedImage,
		ImageOutputTokens:      outputImage,
	}
	if usage.TextInputTokens == 0 && usage.CachedTextInputTokens == 0 &&
		usage.ImageInputTokens == 0 && usage.CachedImageInputTokens == 0 &&
		usage.ImageOutputTokens == 0 {
		return nil
	}
	return usage
}

func jsonObject(parent map[string]json.RawMessage, keys ...string) map[string]json.RawMessage {
	raw := jsonRaw(parent, keys...)
	if len(raw) == 0 {
		return nil
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return nil
	}
	return obj
}

func jsonInt(parent map[string]json.RawMessage, keys ...string) int {
	raw := jsonRaw(parent, keys...)
	if len(raw) == 0 {
		return 0
	}
	var n int
	if json.Unmarshal(raw, &n) == nil {
		return n
	}
	return 0
}

func jsonRaw(parent map[string]json.RawMessage, keys ...string) json.RawMessage {
	if parent == nil {
		return nil
	}
	for _, key := range keys {
		if raw, ok := parent[key]; ok {
			return raw
		}
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// AdjustBillingOnComplete 在欢畅带回 usage 时，用调用方模型上已有的阶梯表达式重算。
// 视频任务和没有 usage 的图片任务返回 0，保持预扣。
func (a *TaskAdaptor) AdjustBillingOnComplete(task *model.Task, result *relaycommon.TaskInfo) int {
	if task == nil || result == nil || result.TokenUsage == nil {
		return 0
	}
	name := ""
	if task.PrivateData.BillingContext != nil {
		name = task.PrivateData.BillingContext.OriginModelName
	}
	if gptImageUpstreamID(name) == "" && gptImageUpstreamID(task.Properties.OriginModelName) == "" && gptImageUpstreamID(task.Properties.UpstreamModelName) == "" {
		return 0
	}
	return imageTokenQuota(task, *result.TokenUsage)
}

func imageTokenQuota(task *model.Task, usage relaycommon.TaskTokenUsage) int {
	bc := task.PrivateData.BillingContext
	if bc == nil || strings.TrimSpace(bc.BillingExpr) == "" {
		return 0
	}
	groupRatio := bc.GroupRatio
	if groupRatio <= 0 {
		groupRatio = 1
	}
	quotaPerUnit := bc.QuotaPerUnit
	if quotaPerUnit <= 0 {
		quotaPerUnit = common.QuotaPerUnit
	}
	expr := strings.TrimSpace(bc.BillingExpr)
	snap := &billingexpr.BillingSnapshot{
		BillingMode:  "tiered_expr",
		ExprString:   expr,
		ExprHash:     billingexpr.ExprHashString(expr),
		GroupRatio:   groupRatio,
		QuotaPerUnit: quotaPerUnit,
		ExprVersion:  billingexpr.ExprVersion(expr),
	}
	result, err := billingexpr.ComputeTieredQuota(snap, billingexpr.TokenParams{
		P:    float64(usage.TextInputTokens),
		CR:   float64(usage.CachedTextInputTokens),
		Img:  float64(usage.ImageInputTokens),
		CC:   float64(usage.CachedImageInputTokens),
		ImgO: float64(usage.ImageOutputTokens),
	})
	if err != nil {
		return 0
	}
	return result.ActualQuotaAfterGroup
}
