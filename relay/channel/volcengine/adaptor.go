package volcengine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	channelconstant "github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/claude"
	"github.com/QuantumNous/new-api/relay/channel/openai"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/QuantumNous/new-api/types"
	"github.com/tidwall/sjson"

	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
)

const (
	contextKeyTTSRequest     = "volcengine_tts_request"
	contextKeyResponseFormat = "response_format"
)

type Adaptor struct {
}

func (a *Adaptor) ConvertGeminiRequest(*gin.Context, *relaycommon.RelayInfo, *dto.GeminiChatRequest) (any, error) {
	//TODO implement me
	return nil, errors.New("not implemented")
}

func (a *Adaptor) ConvertClaudeRequest(c *gin.Context, info *relaycommon.RelayInfo, req *dto.ClaudeRequest) (any, error) {
	if _, ok := channelconstant.ChannelSpecialBases[info.ChannelBaseUrl]; ok {
		adaptor := claude.Adaptor{}
		return adaptor.ConvertClaudeRequest(c, info, req)
	}
	adaptor := openai.Adaptor{}
	return adaptor.ConvertClaudeRequest(c, info, req)
}

func (a *Adaptor) ConvertAudioRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.AudioRequest) (io.Reader, error) {
	if info.RelayMode != constant.RelayModeAudioSpeech {
		return nil, errors.New("unsupported audio relay mode")
	}

	appID, token, err := parseVolcengineAuth(info.ApiKey)
	if err != nil {
		return nil, err
	}

	voiceType := mapVoiceType(request.Voice)
	speedRatio := lo.FromPtrOr(request.Speed, 0.0)
	encoding := mapEncoding(request.ResponseFormat)

	c.Set(contextKeyResponseFormat, encoding)

	volcRequest := VolcengineTTSRequest{
		App: VolcengineTTSApp{
			AppID:   appID,
			Token:   token,
			Cluster: "volcano_tts",
		},
		User: VolcengineTTSUser{
			UID: "openai_relay_user",
		},
		Audio: VolcengineTTSAudio{
			VoiceType:  voiceType,
			Encoding:   encoding,
			SpeedRatio: speedRatio,
			Rate:       24000,
		},
		Request: VolcengineTTSReqInfo{
			ReqID:     generateRequestID(),
			Text:      request.Input,
			Operation: "submit",
			Model:     info.OriginModelName,
		},
	}

	if len(request.Metadata) > 0 {
		if err = json.Unmarshal(request.Metadata, &volcRequest); err != nil {
			return nil, fmt.Errorf("error unmarshalling metadata to volcengine request: %w", err)
		}
	}

	c.Set(contextKeyTTSRequest, volcRequest)

	if volcRequest.Request.Operation == "submit" {
		info.IsStream = true
	}

	jsonData, err := json.Marshal(volcRequest)
	if err != nil {
		return nil, fmt.Errorf("error marshalling volcengine request: %w", err)
	}

	return bytes.NewReader(jsonData), nil
}

// ImageGenRequest 是发往火山引擎图像生成 API 的请求结构（导出供 task adaptor 复用）。
// 标准 OpenAI 的 n 字段会被映射为 sequential_image_generation / sequential_image_generation_options。
type ImageGenRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	// 图生图 / 多图融合输入，对应 OpenAI 的 image 字段（string 或 string 数组）
	Image          json.RawMessage `json:"image,omitempty"`
	Size           string          `json:"size,omitempty"`
	ResponseFormat string          `json:"response_format,omitempty"`
	// 仅 doubao-seedream-5-0 支持，可选 "png" / "jpeg"，对应 OpenAI output_format
	OutputFormat json.RawMessage `json:"output_format,omitempty"`
	Watermark    *bool           `json:"watermark,omitempty"`
	// 渠道专属参数，通过 extra_fields 传入
	GuidanceScale *float64 `json:"guidance_scale,omitempty"`
	// 组图生成参数：n == 1 时不填（单图），n > 1 时由 adaptor 自动填充
	SequentialImageGeneration        string                  `json:"sequential_image_generation,omitempty"`
	SequentialImageGenerationOptions *ImageGenSequentialOpts `json:"sequential_image_generation_options,omitempty"`
	// 以下字段由 extra_fields 的扁平参数组装，不接受调用方直接写嵌套对象。
	Background                *string                        `json:"background,omitempty"`
	LayerDecomposition        *bool                          `json:"layer_decomposition,omitempty"`
	OptimizePromptOptions     *ImageGenOptimizePromptOptions `json:"optimize_prompt_options,omitempty"`
	LayerDecompositionOptions *ImageGenLayerOptions         `json:"layer_decomposition_options,omitempty"`
}

// ImageGenSequentialOpts 组图生成选项（导出供复用）。
type ImageGenSequentialOpts struct {
	MaxImages uint `json:"max_images"`
}

// ImageGenOptimizePromptOptions 是火山的提示词优化配置。
type ImageGenOptimizePromptOptions struct {
	Mode string `json:"mode,omitempty"`
}

// ImageGenLayerOptions 是火山的图层拆分配置，仅 Seedream 5.5 使用。
type ImageGenLayerOptions struct {
	MaxImages       *int  `json:"max_images,omitempty"`
	TextRecognition *bool `json:"text_recognition,omitempty"`
}

// ConvertToImageGenRequest 将标准 dto.ImageRequest 转换为火山引擎图像生成请求格式。
// 同步接口（/v1/images/generations）和后台异步任务均调用此函数，保持请求结构一致。
// 火山图片只有一个 size。调用方传宽x高时原样转发。
// 没传 size 时，resolution 缺省按 2K，ratio 缺省按 1:1，再映射成宽x高。
func ConvertToImageGenRequest(request dto.ImageRequest) (ImageGenRequest, error) {
	r := ImageGenRequest{
		Model:          request.Model,
		Prompt:         request.Prompt,
		Image:          request.Image,
		Size:           request.Size,
		ResponseFormat: request.ResponseFormat,
		OutputFormat:   request.OutputFormat,
		Watermark:      request.Watermark,
	}

	// 将 extra_fields 中的渠道专属参数合并（如 guidance_scale）
	if len(request.ExtraFields) > 0 {
		_ = json.Unmarshal(request.ExtraFields, &r)
	}

	resolution := relaycommon.ExtraString(request.Extra, "resolution")
	ratio := relaycommon.ExtraString(request.Extra, "ratio")
	if !seedreamLayerRequested(request.ExtraFields) && r.Size == "" && seedreamPixelTable(request.Model) != nil {
		if resolution == "" {
			resolution = "2K"
		}
		if ratio == "" {
			ratio = "1:1"
		}
		if px, ok := seedreamPixelSize(request.Model, resolution, ratio); ok {
			r.Size = px
		} else {
			r.Size = resolution
			if ratio != "1:1" {
				r.Prompt = appendAspectRatio(r.Prompt, ratio)
			}
		}
	} else if r.Size == "" && resolution != "" && ratio != "" {
		r.Size = resolution
		r.Prompt = appendAspectRatio(r.Prompt, ratio)
	} else if r.Size == "" && resolution != "" {
		r.Size = resolution
	} else if r.Size == "" && ratio != "" {
		r.Prompt = appendAspectRatio(r.Prompt, ratio)
	}

	// n > 1 时映射为组图生成参数；n == 1 或未传时保持单图模式，不传 sequential 参数
	n := 0
	if request.N != nil {
		n = int(*request.N)
	}
	if n > 1 {
		r.SequentialImageGeneration = "auto"
		r.SequentialImageGenerationOptions = &ImageGenSequentialOpts{
			MaxImages: *request.N,
		}
	}
	if err := applySeedreamExtras(&r, seedreamInput{
		Model:        request.Model,
		Size:         request.Size,
		Resolution:   resolution,
		Ratio:        ratio,
		OutputFormat: rawJSONString(request.OutputFormat),
		ImageCount:   seedreamImageCount(request.Image),
		N:            n,
		Extra:        request.ExtraFields,
	}); err != nil {
		return ImageGenRequest{}, err
	}

	return r, nil
}

// appendAspectRatio 把宽高比写进 prompt。火山图片接口没有 ratio 字段。
func appendAspectRatio(prompt, ratio string) string {
	line := "宽高比 " + strings.TrimSpace(ratio)
	if strings.Contains(prompt, line) {
		return prompt
	}
	prompt = strings.TrimRight(prompt, "\n")
	if prompt == "" {
		return line
	}
	return prompt + "\n" + line
}

func (a *Adaptor) ConvertImageRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.ImageRequest) (any, error) {
	switch info.RelayMode {
	case constant.RelayModeImagesGenerations:
		converted, err := ConvertToImageGenRequest(request)
		if err != nil {
			return nil, err
		}
		return converted, nil
	// 根据官方文档,并没有发现豆包生图支持表单请求:https://www.volcengine.com/docs/82379/1824121
	//case constant.RelayModeImagesEdits:
	//
	//	var requestBody bytes.Buffer
	//	writer := multipart.NewWriter(&requestBody)
	//
	//	writer.WriteField("model", request.Model)
	//
	//	formData := c.Request.PostForm
	//	for key, values := range formData {
	//		if key == "model" {
	//			continue
	//		}
	//		for _, value := range values {
	//			writer.WriteField(key, value)
	//		}
	//	}
	//
	//	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
	//		return nil, errors.New("failed to parse multipart form")
	//	}
	//
	//	if c.Request.MultipartForm != nil && c.Request.MultipartForm.File != nil {
	//		var imageFiles []*multipart.FileHeader
	//		var exists bool
	//
	//		if imageFiles, exists = c.Request.MultipartForm.File["image"]; !exists || len(imageFiles) == 0 {
	//			if imageFiles, exists = c.Request.MultipartForm.File["image[]"]; !exists || len(imageFiles) == 0 {
	//				foundArrayImages := false
	//				for fieldName, files := range c.Request.MultipartForm.File {
	//					if strings.HasPrefix(fieldName, "image[") && len(files) > 0 {
	//						foundArrayImages = true
	//						for _, file := range files {
	//							imageFiles = append(imageFiles, file)
	//						}
	//					}
	//				}
	//
	//				if !foundArrayImages && (len(imageFiles) == 0) {
	//					return nil, errors.New("image is required")
	//				}
	//			}
	//		}
	//
	//		for i, fileHeader := range imageFiles {
	//			file, err := fileHeader.Open()
	//			if err != nil {
	//				return nil, fmt.Errorf("failed to open image file %d: %w", i, err)
	//			}
	//			defer file.Close()
	//
	//			fieldName := "image"
	//			if len(imageFiles) > 1 {
	//				fieldName = "image[]"
	//			}
	//
	//			mimeType := detectImageMimeType(fileHeader.Filename)
	//
	//			h := make(textproto.MIMEHeader)
	//			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, fieldName, fileHeader.Filename))
	//			h.Set("Content-Type", mimeType)
	//
	//			part, err := writer.CreatePart(h)
	//			if err != nil {
	//				return nil, fmt.Errorf("create form part failed for image %d: %w", i, err)
	//			}
	//
	//			if _, err := io.Copy(part, file); err != nil {
	//				return nil, fmt.Errorf("copy file failed for image %d: %w", i, err)
	//			}
	//		}
	//
	//		if maskFiles, exists := c.Request.MultipartForm.File["mask"]; exists && len(maskFiles) > 0 {
	//			maskFile, err := maskFiles[0].Open()
	//			if err != nil {
	//				return nil, errors.New("failed to open mask file")
	//			}
	//			defer maskFile.Close()
	//
	//			mimeType := detectImageMimeType(maskFiles[0].Filename)
	//
	//			h := make(textproto.MIMEHeader)
	//			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="mask"; filename="%s"`, maskFiles[0].Filename))
	//			h.Set("Content-Type", mimeType)
	//
	//			maskPart, err := writer.CreatePart(h)
	//			if err != nil {
	//				return nil, errors.New("create form file failed for mask")
	//			}
	//
	//			if _, err := io.Copy(maskPart, maskFile); err != nil {
	//				return nil, errors.New("copy mask file failed")
	//			}
	//		}
	//	} else {
	//		return nil, errors.New("no multipart form data found")
	//	}
	//
	//	writer.Close()
	//	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	//	return bytes.NewReader(requestBody.Bytes()), nil

	default:
		return request, nil
	}
}

func detectImageMimeType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		if strings.HasPrefix(ext, ".jp") {
			return "image/jpeg"
		}
		return "image/png"
	}
}

func (a *Adaptor) Init(info *relaycommon.RelayInfo) {
}

func (a *Adaptor) GetRequestURL(info *relaycommon.RelayInfo) (string, error) {
	baseUrl := info.ChannelBaseUrl
	if baseUrl == "" {
		baseUrl = channelconstant.ChannelBaseURLs[channelconstant.ChannelTypeVolcEngine]
	}
	specialPlan, hasSpecialPlan := channelconstant.ChannelSpecialBases[baseUrl]

	switch info.RelayFormat {
	case types.RelayFormatClaude:
		if hasSpecialPlan && specialPlan.ClaudeBaseURL != "" {
			return fmt.Sprintf("%s/v1/messages", specialPlan.ClaudeBaseURL), nil
		}
		if strings.HasPrefix(info.UpstreamModelName, "bot") {
			return fmt.Sprintf("%s/api/v3/bots/chat/completions", baseUrl), nil
		}
		return fmt.Sprintf("%s/api/v3/chat/completions", baseUrl), nil
	default:
		switch info.RelayMode {
		case constant.RelayModeChatCompletions:
			if hasSpecialPlan && specialPlan.OpenAIBaseURL != "" {
				return fmt.Sprintf("%s/chat/completions", specialPlan.OpenAIBaseURL), nil
			}
			if strings.HasPrefix(info.UpstreamModelName, "bot") {
				return fmt.Sprintf("%s/api/v3/bots/chat/completions", baseUrl), nil
			}
			return fmt.Sprintf("%s/api/v3/chat/completions", baseUrl), nil
		case constant.RelayModeEmbeddings:
			return fmt.Sprintf("%s/api/v3/embeddings", baseUrl), nil
		//豆包的图生图也走generations接口: https://www.volcengine.com/docs/82379/1824121
		case constant.RelayModeImagesGenerations, constant.RelayModeImagesEdits:
			return fmt.Sprintf("%s/api/v3/images/generations", baseUrl), nil
		//case constant.RelayModeImagesEdits:
		//	return fmt.Sprintf("%s/api/v3/images/edits", baseUrl), nil
		case constant.RelayModeRerank:
			return fmt.Sprintf("%s/api/v3/rerank", baseUrl), nil
		case constant.RelayModeResponses:
			return fmt.Sprintf("%s/api/v3/responses", baseUrl), nil
		case constant.RelayModeAudioSpeech:
			if baseUrl == channelconstant.ChannelBaseURLs[channelconstant.ChannelTypeVolcEngine] {
				return "wss://openspeech.bytedance.com/api/v1/tts/ws_binary", nil
			}
			return fmt.Sprintf("%s/v1/audio/speech", baseUrl), nil
		default:
		}
	}
	return "", fmt.Errorf("unsupported relay mode: %d", info.RelayMode)
}

func (a *Adaptor) SetupRequestHeader(c *gin.Context, req *http.Header, info *relaycommon.RelayInfo) error {
	channel.SetupApiRequestHeader(info, c, req)

	if info.RelayMode == constant.RelayModeAudioSpeech {
		parts := strings.Split(info.ApiKey, "|")
		if len(parts) == 2 {
			req.Set("Authorization", "Bearer;"+parts[1])
		}
		req.Set("Content-Type", "application/json")
		return nil
	} else if info.RelayMode == constant.RelayModeImagesEdits {
		req.Set("Content-Type", gin.MIMEJSON)
	}

	req.Set("Authorization", "Bearer "+info.ApiKey)
	return nil
}

func (a *Adaptor) ConvertOpenAIRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeneralOpenAIRequest) (any, error) {
	if request == nil {
		return nil, errors.New("request is nil")
	}

	if !model_setting.ShouldPreserveThinkingSuffix(info.OriginModelName) &&
		strings.HasSuffix(info.UpstreamModelName, "-thinking") &&
		strings.HasPrefix(info.UpstreamModelName, "deepseek") {
		info.UpstreamModelName = strings.TrimSuffix(info.UpstreamModelName, "-thinking")
		request.Model = info.UpstreamModelName
		request.THINKING = json.RawMessage(`{"type": "enabled"}`)
	}
	return request, nil
}

func (a *Adaptor) ConvertRerankRequest(c *gin.Context, relayMode int, request dto.RerankRequest) (any, error) {
	return nil, nil
}

func (a *Adaptor) ConvertEmbeddingRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.EmbeddingRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) ConvertOpenAIResponsesRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.OpenAIResponsesRequest) (any, error) {
	return request, nil
}

func (a *Adaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (any, error) {
	if info.RelayMode == constant.RelayModeAudioSpeech {
		baseUrl := info.ChannelBaseUrl
		if baseUrl == "" {
			baseUrl = channelconstant.ChannelBaseURLs[channelconstant.ChannelTypeVolcEngine]
		}

		if baseUrl == channelconstant.ChannelBaseURLs[channelconstant.ChannelTypeVolcEngine] {
			if info.IsStream {
				return nil, nil
			}
		}
	}
	return channel.DoApiRequest(a, c, info, requestBody)
}

func (a *Adaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (usage any, err *types.NewAPIError) {
	if info.RelayFormat == types.RelayFormatClaude {
		if _, ok := channelconstant.ChannelSpecialBases[info.ChannelBaseUrl]; ok {
			adaptor := claude.Adaptor{}
			return adaptor.DoResponse(c, resp, info)
		}
	}

	if info.RelayMode == constant.RelayModeAudioSpeech {
		encoding := mapEncoding(c.GetString(contextKeyResponseFormat))
		if info.IsStream {
			volcRequestInterface, exists := c.Get(contextKeyTTSRequest)
			if !exists {
				return nil, types.NewErrorWithStatusCode(
					errors.New("volcengine TTS request not found in context"),
					types.ErrorCodeBadRequestBody,
					http.StatusInternalServerError,
				)
			}

			volcRequest, ok := volcRequestInterface.(VolcengineTTSRequest)
			if !ok {
				return nil, types.NewErrorWithStatusCode(
					errors.New("invalid volcengine TTS request type"),
					types.ErrorCodeBadRequestBody,
					http.StatusInternalServerError,
				)
			}

			// Get the WebSocket URL
			requestURL, urlErr := a.GetRequestURL(info)
			if urlErr != nil {
				return nil, types.NewErrorWithStatusCode(
					urlErr,
					types.ErrorCodeBadRequestBody,
					http.StatusInternalServerError,
				)
			}
			return handleTTSWebSocketResponse(c, requestURL, volcRequest, info, encoding)
		}
		return handleTTSResponse(c, resp, info, encoding)
	}

	// 图片生成接口：多退少补——实际生成数与请求 n 不符时按实际数量计费（包括多图补扣）。
	// 需要用实际生成数修正计费，支持两种计费路径：
	//   1. UsePrice（price-based）→ 修正 OtherRatios["n"]，image_handler.go 会读取
	//   2. tiered_expr → 修正 BillingRequestInput.Body 里的 n 字段，param("n") 从中读取
	if info.RelayMode == constant.RelayModeImagesGenerations && resp != nil {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr == nil && len(bodyBytes) > 0 {
			var imgResp dto.ImageResponse
			if json.Unmarshal(bodyBytes, &imgResp) == nil && len(imgResp.Data) > 0 {
				actualN := len(imgResp.Data)
				logger.LogInfo(c, fmt.Sprintf("[volcengine] sync image billing: actualN=%d, UsePrice=%v, OtherRatios=%v", actualN, info.PriceData.UsePrice, info.PriceData.OtherRatios))

				// 路径 1：price-based 计费（UsePrice=true）→ 修正 OtherRatios["n"]
				// 仅限 UsePrice 模型，ratio 模型不用 OtherRatios["n"] 计费，注入会错误地乘以 n 倍
				if info.PriceData.UsePrice {
					info.PriceData.AddOtherRatio("n", float64(actualN))
				}

				// 路径 2：tiered_expr 计费 → 修正 BillingRequestInput.Body 里的 n
				// param("n") 在 settle 阶段直接从请求 body JSON 读取，必须在这里覆盖
				// 仅在 TieredBillingSnapshot 存在时才有效（其他模式 TryTieredSettle 会直接跳过）
				if info.TieredBillingSnapshot != nil &&
					info.BillingRequestInput != nil && len(info.BillingRequestInput.Body) > 0 {
					if newBody, sjsonErr := sjson.SetBytes(info.BillingRequestInput.Body, "n", actualN); sjsonErr == nil {
						updated := billingexpr.RequestInput{
							Headers: info.BillingRequestInput.Headers,
							Body:    newBody,
						}
						info.BillingRequestInput = &updated
					}
				}

				logger.LogInfo(c, fmt.Sprintf("[volcengine] sync image billing after fix: OtherRatios=%v, n_in_body=%d", info.PriceData.OtherRatios, actualN))
			}
			// 恢复 body 供 OpenAI adaptor 继续读取
			resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}
	}

	adaptor := openai.Adaptor{}
	usage, err = adaptor.DoResponse(c, resp, info)
	return
}

func (a *Adaptor) GetModelList() []string {
	return ModelList
}

func (a *Adaptor) GetChannelName() string {
	return ChannelName
}
