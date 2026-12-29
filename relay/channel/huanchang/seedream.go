package huanchang

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/relay/channel/volcengine"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

const (
	seedreamPath         = "/v1/images/generations"
	domesticImageBaseURL = "https://ai-aigc.fzyinghe.com"
	domesticVideoHost    = "api-aigc.fzyinghe.com"
	hcModelSuffix        = "-hc"
	maxImageErrBodyLen   = 512
)

// SeedreamUpstreamRequest 是发往欢畅国内 /v1/images/generations 的报文。
// 只包含欢畅文档列出的字段，不带火山组图参数、resolution、ratio、extra_fields 壳或内部 -hc 尾缀。
type SeedreamUpstreamRequest struct {
	Model                     string                      `json:"model"`
	Prompt                    string                      `json:"prompt,omitempty"`
	Image                     any                         `json:"image,omitempty"`
	Size                      string                      `json:"size,omitempty"`
	ResponseFormat            string                      `json:"response_format,omitempty"`
	OutputFormat              string                      `json:"output_format,omitempty"`
	Watermark                 *bool                       `json:"watermark,omitempty"`
	Background                *string                     `json:"background,omitempty"`
	LayerDecomposition        *bool                       `json:"layer_decomposition,omitempty"`
	OptimizePromptOptions     *SeedreamOptimizePromptOpts `json:"optimize_prompt_options,omitempty"`
	LayerDecompositionOptions *SeedreamLayerOptions       `json:"layer_decomposition_options,omitempty"`
}

type SeedreamOptimizePromptOpts struct {
	Mode string `json:"mode,omitempty"`
}

type SeedreamLayerOptions struct {
	MaxImages       *int  `json:"max_images,omitempty"`
	TextRecognition *bool `json:"text_recognition,omitempty"`
}

// SeedreamInput 汇总同步 ImageRequest 与异步 TaskSubmitReq 的公共输入。
type SeedreamInput struct {
	Model          string
	Prompt         string
	Size           string
	Resolution     string
	Ratio          string
	OutputFormat   string
	ResponseFormat string
	Watermark      *bool
	N              int
	Images         []string
	Extra          json.RawMessage
}

type seedreamFlatExtra struct {
	OptimizePromptMode *string `json:"optimize_prompt_mode"`
	LayerDecomposition *bool   `json:"layer_decomposition"`
	LayerMaxImages     *int    `json:"layer_max_images"`
	TextRecognition    *bool   `json:"text_recognition"`
	Background         *string `json:"background"`
}

// SeedreamUpstreamModel 精确识别欢畅国内支持的三个 Seedream 公开模型名，自动去掉内部 -hc 尾缀。
func SeedreamUpstreamModel(name string) (string, bool) {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, hcModelSuffix)
	name = strings.TrimSpace(name)
	switch name {
	case "doubao-seedream-5.5", "doubao-seedream-5.0-pro", "doubao-seedream-5.0-flash":
		return name, true
	default:
		return "", false
	}
}

func hostOf(baseURL string) string {
	if u, err := url.Parse(strings.TrimSpace(baseURL)); err == nil && u.Hostname() != "" {
		return strings.ToLower(u.Hostname())
	}
	raw := strings.TrimSpace(baseURL)
	raw = strings.TrimPrefix(raw, "https://")
	raw = strings.TrimPrefix(raw, "http://")
	if idx := strings.IndexAny(raw, "/:"); idx >= 0 {
		raw = raw[:idx]
	}
	return strings.ToLower(raw)
}

// IsOverseasBaseURL 识别欢畅海外平台域名（yseeai.com），国内 doubao-* Seedream 不在海外渠道接管。
func IsOverseasBaseURL(baseURL string) bool {
	host := hostOf(baseURL)
	return host == "yseeai.com" || strings.HasSuffix(host, ".yseeai.com")
}

// SeedreamModelFromBase 按候选名字顺序解析欢畅国内 Seedream 上游模型编码；海外渠道域名直接返回 false。
func SeedreamModelFromBase(baseURL string, names ...string) (string, bool) {
	if IsOverseasBaseURL(baseURL) {
		return "", false
	}
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			continue
		}
		if model, ok := SeedreamUpstreamModel(name); ok {
			return model, true
		}
	}
	return "", false
}

// SeedreamRequestURL 国内 Seedream 同步图片入口在 ai-aigc.fzyinghe.com/v1/images/generations；
// api-aigc.fzyinghe.com 只挂视频等任务接口（该路径返回请求地址不存在），两者共用欢畅平台 Key。
// 自建反代等非默认域名按渠道 baseURL 原样拼接。
func SeedreamRequestURL(baseURL string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" || hostOf(base) == domesticVideoHost {
		return domesticImageBaseURL + seedreamPath
	}
	return base + seedreamPath
}

func SeedreamInputFromImageRequest(modelName string, req *dto.ImageRequest) SeedreamInput {
	if req == nil {
		return SeedreamInput{}
	}
	n := 1
	if req.N != nil && *req.N > 0 {
		n = int(*req.N)
	}
	images := rawStringList(req.Images)
	if len(images) == 0 {
		images = rawStringList(req.Image)
	}
	return SeedreamInput{
		Model:          modelName,
		Prompt:         req.Prompt,
		Size:           strings.TrimSpace(req.Size),
		Resolution:     relaycommon.ExtraString(req.Extra, "resolution"),
		Ratio:          relaycommon.ExtraString(req.Extra, "ratio"),
		OutputFormat:   rawJSONString(req.OutputFormat),
		ResponseFormat: strings.TrimSpace(req.ResponseFormat),
		Watermark:      req.Watermark,
		N:              n,
		Images:         images,
		Extra:          req.ExtraFields,
	}
}

func SeedreamInputFromTaskReq(modelName string, req *relaycommon.TaskSubmitReq) SeedreamInput {
	if req == nil {
		return SeedreamInput{}
	}
	n := req.N
	if n <= 0 {
		n = 1
	}
	images := append([]string(nil), req.Images...)
	if len(images) == 0 && strings.TrimSpace(req.Image) != "" {
		images = []string{strings.TrimSpace(req.Image)}
	}
	var extra json.RawMessage
	if len(req.Metadata) > 0 {
		extra, _ = common.Marshal(req.Metadata)
	}
	return SeedreamInput{
		Model:          modelName,
		Prompt:         req.Prompt,
		Size:           strings.TrimSpace(req.Size),
		Resolution:     strings.TrimSpace(req.Resolution),
		Ratio:          strings.TrimSpace(req.Ratio),
		OutputFormat:   strings.ToLower(strings.TrimSpace(req.OutputFormat)),
		ResponseFormat: strings.TrimSpace(req.ResponseFormat),
		Watermark:      req.Watermark,
		N:              n,
		Images:         images,
		Extra:          extra,
	}
}

func parseFlatExtra(raw json.RawMessage) (seedreamFlatExtra, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return seedreamFlatExtra{}, true
	}
	var parsed seedreamFlatExtra
	if err := common.Unmarshal(raw, &parsed); err != nil {
		return seedreamFlatExtra{}, false
	}
	return parsed, true
}

// ValidateSeedreamInput 复用火山 Seedream 扩展参数与像素范围校验，保证欢畅与火山/对外的校验口径一致。
func ValidateSeedreamInput(in SeedreamInput) error {
	model, ok := SeedreamUpstreamModel(in.Model)
	if !ok {
		return fmt.Errorf("unsupported huanchang seedream model %q", in.Model)
	}
	parsed, ok := parseFlatExtra(in.Extra)
	if !ok {
		return fmt.Errorf("extra_fields is invalid")
	}
	layer := parsed.LayerDecomposition != nil && *parsed.LayerDecomposition
	if !layer && strings.TrimSpace(in.Prompt) == "" {
		return fmt.Errorf("prompt is required")
	}
	n := in.N
	if n <= 0 {
		n = 1
	}
	outputFormat := strings.ToLower(strings.TrimSpace(in.OutputFormat))
	return volcengine.ValidateSeedreamImage(model, strings.TrimSpace(in.Size), strings.TrimSpace(in.Resolution), strings.TrimSpace(in.Ratio), outputFormat, len(cleanStrings(in.Images)), n, in.Extra)
}

// BuildSeedreamRequest 生成欢畅原生请求结构。resolution/ratio 在此换算为像素 size，extra_fields 扁平键翻译为原生嵌套结构。
func BuildSeedreamRequest(in SeedreamInput) (*SeedreamUpstreamRequest, error) {
	if err := ValidateSeedreamInput(in); err != nil {
		return nil, err
	}
	model, _ := SeedreamUpstreamModel(in.Model)
	parsed, _ := parseFlatExtra(in.Extra)
	layer := parsed.LayerDecomposition != nil && *parsed.LayerDecomposition

	size := ""
	if layer {
		size = strings.TrimSpace(in.Resolution)
		if size == "" {
			size = "auto"
		}
	} else if trimmed := strings.TrimSpace(in.Size); trimmed != "" {
		size = trimmed
	} else {
		resolution := strings.TrimSpace(in.Resolution)
		if resolution == "" {
			resolution = "2K"
		}
		ratio := strings.TrimSpace(in.Ratio)
		if ratio == "" {
			ratio = "1:1"
		}
		px, ok := volcengine.SeedreamPixelSize(model, resolution, ratio)
		if !ok {
			return nil, fmt.Errorf("cannot map resolution %q and ratio %q to a supported pixel size", resolution, ratio)
		}
		size = px
	}

	body := &SeedreamUpstreamRequest{
		Model:              model,
		Prompt:             strings.TrimSpace(in.Prompt),
		Size:               size,
		ResponseFormat:     strings.TrimSpace(in.ResponseFormat),
		OutputFormat:       strings.ToLower(strings.TrimSpace(in.OutputFormat)),
		Watermark:          in.Watermark,
		LayerDecomposition: parsed.LayerDecomposition,
	}

	images := cleanStrings(in.Images)
	switch len(images) {
	case 0:
	case 1:
		body.Image = images[0]
	default:
		body.Image = images
	}

	if mode := derefTrimString(parsed.OptimizePromptMode); mode != "" {
		body.OptimizePromptOptions = &SeedreamOptimizePromptOpts{Mode: mode}
	}
	if bg := derefTrimString(parsed.Background); bg != "" {
		body.Background = &bg
	}
	if layer {
		opts := &SeedreamLayerOptions{
			MaxImages:       parsed.LayerMaxImages,
			TextRecognition: parsed.TextRecognition,
		}
		if opts.MaxImages != nil || opts.TextRecognition != nil {
			body.LayerDecompositionOptions = opts
		}
	}
	return body, nil
}

func BuildSeedreamRequestBody(in SeedreamInput) ([]byte, error) {
	body, err := BuildSeedreamRequest(in)
	if err != nil {
		return nil, err
	}
	return common.Marshal(body)
}

// SeedreamResult 是从欢畅同步响应中提取出的日志与任务摘要信息。
type SeedreamResult struct {
	URLs         []string
	FirstResult  string
	OutputTokens int
	TotalTokens  int
}

// ParseSeedreamResponse 校验欢畅同步响应并提取图片地址；error 非空或有效图片为空时返回错误。
func ParseSeedreamResponse(body []byte) (*SeedreamResult, error) {
	var envelope struct {
		Code  json.RawMessage `json:"code"`
		Msg   string          `json:"msg"`
		Error json.RawMessage `json:"error"`
	}
	if err := common.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("unmarshal image response failed: %w", err)
	}
	if errText := strings.TrimSpace(string(envelope.Error)); errText != "" && errText != "null" && errText != "{}" {
		msg := extractUpstreamErrorMessage(envelope.Error)
		if msg == "" {
			msg = errText
		}
		return nil, fmt.Errorf("upstream returned error: %s", truncateText(msg, maxImageErrBodyLen))
	}
	if codeText := strings.TrimSpace(string(envelope.Code)); codeText != "" && codeText != "null" {
		var code int
		if err := common.Unmarshal(envelope.Code, &code); err == nil && code != 0 && code != http.StatusOK {
			msg := strings.TrimSpace(envelope.Msg)
			if msg == "" {
				msg = "business error"
			}
			return nil, fmt.Errorf("upstream code %d: %s", code, truncateText(msg, maxImageErrBodyLen))
		}
	}

	var imgResp dto.ImageResponse
	if err := common.Unmarshal(body, &imgResp); err != nil {
		return nil, fmt.Errorf("unmarshal image response failed: %w", err)
	}

	result := &SeedreamResult{}
	for _, item := range imgResp.Data {
		if u := strings.TrimSpace(item.Url); u != "" {
			result.URLs = append(result.URLs, u)
			if result.FirstResult == "" {
				result.FirstResult = u
			}
			continue
		}
		if b64 := strings.TrimSpace(item.B64Json); b64 != "" {
			if result.FirstResult == "" {
				mime := "image/png"
				if strings.EqualFold(item.OutputFormat, "jpeg") || strings.EqualFold(item.OutputFormat, "jpg") {
					mime = "image/jpeg"
				}
				result.FirstResult = "data:" + mime + ";base64," + b64
			}
		}
	}
	if len(result.URLs) == 0 && result.FirstResult == "" {
		return nil, fmt.Errorf("image generation returned empty data: %s", truncateText(strings.TrimSpace(string(body)), 300))
	}
	if imgResp.Usage != nil {
		result.OutputTokens = imgResp.Usage.OutputTokens
		result.TotalTokens = imgResp.Usage.TotalTokens
	}
	return result, nil
}

func extractUpstreamErrorMessage(raw json.RawMessage) string {
	var obj struct {
		Message string `json:"message"`
		Code    any    `json:"code"`
	}
	if err := common.Unmarshal(raw, &obj); err != nil {
		return ""
	}
	if obj.Message == "" {
		return ""
	}
	if obj.Code != nil {
		return fmt.Sprintf("%v: %s", obj.Code, obj.Message)
	}
	return obj.Message
}

func rawJSONString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := common.Unmarshal(raw, &s); err == nil {
		return strings.TrimSpace(s)
	}
	return ""
}

func rawStringList(raw json.RawMessage) []string {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var one string
	if err := common.Unmarshal(raw, &one); err == nil {
		if s := strings.TrimSpace(one); s != "" {
			return []string{s}
		}
		return nil
	}
	var many []string
	if err := common.Unmarshal(raw, &many); err == nil {
		return cleanStrings(many)
	}
	return nil
}

func cleanStrings(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if t := strings.TrimSpace(s); t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func derefTrimString(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func truncateText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
