package huanchang

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

// Adaptor 是渠道类型 64（欢畅）的同步生图包装适配器。
// 只接管国内渠道的 3 个 Seedream 模型，其余请求全部委托给嵌入的原同步适配器（渠道 64 默认 openai.Adaptor）。
type Adaptor struct {
	channel.Adaptor
	baseURL string
}

func NewAdaptor(fallback channel.Adaptor) *Adaptor {
	return &Adaptor{Adaptor: fallback}
}

func (a *Adaptor) Init(info *relaycommon.RelayInfo) {
	if a.Adaptor != nil {
		a.Adaptor.Init(info)
	}
	if info != nil {
		a.baseURL = info.ChannelBaseUrl
	}
}

func (a *Adaptor) channelBaseURL(info *relaycommon.RelayInfo) string {
	if info != nil && info.ChannelBaseUrl != "" {
		return info.ChannelBaseUrl
	}
	return a.baseURL
}

func (a *Adaptor) seedreamModel(info *relaycommon.RelayInfo, names ...string) (string, bool) {
	return SeedreamModelFromBase(a.channelBaseURL(info), names...)
}

func (a *Adaptor) GetRequestURL(info *relaycommon.RelayInfo) (string, error) {
	if info != nil {
		if _, ok := a.seedreamModel(info, info.UpstreamModelName, info.OriginModelName); ok {
			return SeedreamRequestURL(a.channelBaseURL(info)), nil
		}
	}
	return a.Adaptor.GetRequestURL(info)
}

func (a *Adaptor) SetupRequestHeader(c *gin.Context, req *http.Header, info *relaycommon.RelayInfo) error {
	if info != nil {
		if _, ok := a.seedreamModel(info, info.UpstreamModelName, info.OriginModelName); ok {
			channel.SetupApiRequestHeader(info, c, req)
			req.Set("Content-Type", "application/json")
			req.Set("Accept", "application/json")
			req.Set("Authorization", "Bearer "+info.ApiKey)
			return nil
		}
	}
	return a.Adaptor.SetupRequestHeader(c, req, info)
}

func (a *Adaptor) ConvertImageRequest(c *gin.Context, info *relaycommon.RelayInfo, request dto.ImageRequest) (any, error) {
	if info != nil && info.RelayMode == relayconstant.RelayModeImagesGenerations {
		if model, ok := a.seedreamModel(info, info.UpstreamModelName, request.Model, info.OriginModelName); ok {
			in := SeedreamInputFromImageRequest(model, &request)
			body, err := BuildSeedreamRequest(in)
			if err != nil {
				return nil, err
			}
			return body, nil
		}
	}
	return a.Adaptor.ConvertImageRequest(c, info, request)
}

func (a *Adaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (any, error) {
	if info != nil {
		if _, ok := a.seedreamModel(info, info.UpstreamModelName, info.OriginModelName); ok {
			return channel.DoApiRequest(a, c, info, requestBody)
		}
	}
	return a.Adaptor.DoRequest(c, info, requestBody)
}

func (a *Adaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (any, *types.NewAPIError) {
	if info != nil {
		if _, ok := a.seedreamModel(info, info.OriginModelName, info.UpstreamModelName); ok {
			return a.doSeedreamResponse(c, resp)
		}
	}
	return a.Adaptor.DoResponse(c, resp, info)
}

func (a *Adaptor) doSeedreamResponse(c *gin.Context, resp *http.Response) (*dto.Usage, *types.NewAPIError) {
	if resp == nil || resp.Body == nil {
		return nil, types.NewError(fmt.Errorf("nil response from upstream"), types.ErrorCodeBadResponseBody)
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, types.NewError(err, types.ErrorCodeReadResponseBodyFailed)
	}
	resp.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	logger.LogInfo(c, fmt.Sprintf("[huanchang-seedream] sync response: status=%d bytes=%d", resp.StatusCode, len(bodyBytes)))

	if resp.StatusCode != http.StatusOK {
		return nil, service.RelayErrorHandler(c.Request.Context(), resp, false)
	}

	result, err := ParseSeedreamResponse(bodyBytes)
	if err != nil {
		logger.LogError(c, fmt.Sprintf("[huanchang-seedream] sync response invalid: body=%s", truncateText(string(bodyBytes), 2000)))
		return nil, types.NewErrorWithStatusCode(err, types.ErrorCodeBadResponseBody, http.StatusBadGateway)
	}

	service.KeepSyncImageRecord(c, bodyBytes, result.URLs)
	service.KeepRawSyncImageClientResponse(c, bodyBytes)
	return &dto.Usage{}, nil
}
