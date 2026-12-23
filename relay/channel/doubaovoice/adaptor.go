package doubaovoice

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	contextKeyVoiceID  = "doubao_voice_id"
	contextKeyFormat   = "doubao_voice_format"
	contextKeySubtitle = "doubao_voice_subtitle"
)

type Adaptor struct{}

func (a *Adaptor) Init(info *relaycommon.RelayInfo) {}

func (a *Adaptor) GetRequestURL(info *relaycommon.RelayInfo) (string, error) {
	if info.RelayMode != constant.RelayModeAudioSpeech {
		return "", fmt.Errorf("unsupported relay mode: %d", info.RelayMode)
	}
	return "", errors.New("voice id is resolved when sending the request")
}

func (a *Adaptor) SetupRequestHeader(c *gin.Context, req *http.Header, info *relaycommon.RelayInfo) error {
	channel.SetupApiRequestHeader(info, c, req)
	req.Set("X-Api-Key", info.ApiKey)
	req.Set("Content-Type", "application/json")
	req.Set("X-Request-Id", uuid.NewString())
	return nil
}

func (a *Adaptor) ConvertOpenAIRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeneralOpenAIRequest) (any, error) {
	return nil, errors.New("not implemented")
}

func (a *Adaptor) ConvertRerankRequest(c *gin.Context, relayMode int, request dto.RerankRequest) (any, error) {
	return nil, errors.New("not implemented")
}

func (a *Adaptor) ConvertEmbeddingRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.EmbeddingRequest) (any, error) {
	return nil, errors.New("not implemented")
}

func (a *Adaptor) ConvertAudioRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.AudioRequest) (io.Reader, error) {
	if info.RelayMode != constant.RelayModeAudioSpeech {
		return nil, errors.New("unsupported audio relay mode")
	}
	voiceID, format, body, subtitle, err := buildTTSRequest(c, request, info.UpstreamModelName)
	if err != nil {
		return nil, err
	}
	c.Set(contextKeyVoiceID, voiceID)
	c.Set(contextKeyFormat, format)
	c.Set(contextKeySubtitle, subtitle)
	return bytes.NewReader(body), nil
}

func (a *Adaptor) ConvertImageRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.ImageRequest) (any, error) {
	return nil, errors.New("not implemented")
}

func (a *Adaptor) ConvertOpenAIResponsesRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.OpenAIResponsesRequest) (any, error) {
	return nil, errors.New("not implemented")
}

func (a *Adaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (any, error) {
	fullURL, err := RequestURL(info.ChannelBaseUrl, c.GetString(contextKeyVoiceID))
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, fullURL, requestBody)
	if err != nil {
		return nil, err
	}
	headers := req.Header
	if err = a.SetupRequestHeader(c, &headers, info); err != nil {
		return nil, err
	}
	return channel.DoRequest(c, req, info)
}

func (a *Adaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (any, *types.NewAPIError) {
	if resp == nil {
		return nil, types.NewError(errors.New("empty response"), types.ErrorCodeBadResponse)
	}
	defer resp.Body.Close()

	format := c.GetString(contextKeyFormat)
	if format == "" {
		format = "mp3"
	}
	subtitle := c.GetBool(contextKeySubtitle)

	reader := bufio.NewReaderSize(resp.Body, 64*1024)
	wroteHeader := false
	var pending []byte
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			pending = append(pending, line...)
			if pending[len(pending)-1] != '\n' && err == nil {
				continue
			}
			raw := bytes.TrimSpace(pending)
			pending = pending[:0]
			if len(raw) == 0 {
				if err != nil {
					break
				}
				continue
			}
			done, apiErr := handleStreamLine(c, raw, format, subtitle, &wroteHeader)
			if apiErr != nil {
				return nil, apiErr
			}
			if done {
				break
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, types.NewError(err, types.ErrorCodeBadResponse)
		}
	}
	if !wroteHeader {
		return nil, types.NewError(errors.New("upstream returned no audio"), types.ErrorCodeBadResponse)
	}

	usage := &dto.Usage{
		PromptTokens:     info.GetEstimatePromptTokens(),
		CompletionTokens: 0,
		TotalTokens:      info.GetEstimatePromptTokens(),
	}
	return usage, nil
}

func handleStreamLine(c *gin.Context, raw []byte, format string, subtitle bool, wroteHeader *bool) (bool, *types.NewAPIError) {
	var event struct {
		Event  string `json:"event"`
		Audio  string `json:"audio"`
		Reason string `json:"reason"`
		Error  *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &event); err != nil {
		return false, types.NewError(fmt.Errorf("invalid upstream event: %w", err), types.ErrorCodeBadResponse)
	}
	if subtitle {
		return handleSubtitleEvent(c, raw, event.Event, event.Message, event.Error, wroteHeader)
	}
	switch event.Event {
	case "ready", "alignment":
		return false, nil
	case "audio":
		chunk, err := decodeAudioChunk(event.Audio)
		if err != nil {
			return false, types.NewError(fmt.Errorf("invalid audio chunk: %w", err), types.ErrorCodeBadResponse)
		}
		if !*wroteHeader {
			c.Header("Content-Type", contentTypeFor(format))
			c.Status(http.StatusOK)
			*wroteHeader = true
		}
		if len(chunk) > 0 {
			if _, err = c.Writer.Write(chunk); err != nil {
				return false, types.NewError(err, types.ErrorCodeBadResponse)
			}
			c.Writer.Flush()
		}
		return false, nil
	case "final":
		return true, nil
	case "error":
		return false, upstreamTTSError(event.Message, event.Error)
	default:
		return false, nil
	}
}

func handleSubtitleEvent(c *gin.Context, raw []byte, event, message string, eventErr *struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}, wroteHeader *bool) (bool, *types.NewAPIError) {
	if event == "error" && !*wroteHeader {
		return false, upstreamTTSError(message, eventErr)
	}
	if !*wroteHeader {
		c.Header("Content-Type", "application/x-ndjson")
		c.Status(http.StatusOK)
		*wroteHeader = true
	}
	if _, err := c.Writer.Write(append(append([]byte{}, raw...), '\n')); err != nil {
		return false, types.NewError(err, types.ErrorCodeBadResponse)
	}
	c.Writer.Flush()
	if event == "error" {
		return false, upstreamTTSError(message, eventErr)
	}
	return event == "final", nil
}

func upstreamTTSError(message string, eventErr *struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}) *types.NewAPIError {
	msg := message
	if eventErr != nil && eventErr.Message != "" {
		msg = eventErr.Message
	}
	if msg == "" {
		msg = "upstream tts error"
	}
	return types.NewErrorWithStatusCode(errors.New(msg), types.ErrorCodeBadResponse, http.StatusBadGateway)
}

func decodeAudioChunk(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if chunk, err := base64.StdEncoding.DecodeString(s); err == nil {
		return chunk, nil
	}
	if chunk, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return chunk, nil
	}
	if pad := len(s) % 4; pad != 0 {
		s += strings.Repeat("=", 4-pad)
	}
	return base64.StdEncoding.DecodeString(s)
}

func (a *Adaptor) GetModelList() []string {
	return ModelList
}

func (a *Adaptor) GetChannelName() string {
	return ChannelName
}

func (a *Adaptor) ConvertClaudeRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.ClaudeRequest) (any, error) {
	return nil, errors.New("not implemented")
}

func (a *Adaptor) ConvertGeminiRequest(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeminiChatRequest) (any, error) {
	return nil, errors.New("not implemented")
}

// RequestURL builds the upstream streaming URL. Kept separate so GetRequestURL can read the voice id from context.
func RequestURL(baseURL, voiceID string) (string, error) {
	voiceID = strings.TrimSpace(voiceID)
	if voiceID == "" {
		return "", errors.New("voice is required")
	}
	base := strings.TrimRight(baseURL, "/")
	if base == "" {
		base = DefaultBase
	}
	return base + "/api/v3/text-to-speech/" + url.PathEscape(voiceID) + "/streaming", nil
}
