package huanchang

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/relay/channel/openai"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func TestSyncAdaptorDelegationAndSeedream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	a := NewAdaptor(&openai.Adaptor{})
	a.Init(&relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl:    "https://api-aigc.fzyinghe.com",
			ApiKey:            "sk-test",
			UpstreamModelName: "doubao-seedream-5.5-hc",
		},
		OriginModelName: "doubao-seedream-5.5",
		RelayMode:       relayconstant.RelayModeImagesGenerations,
	})

	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl:    "https://api-aigc.fzyinghe.com",
			ApiKey:            "sk-test",
			UpstreamModelName: "doubao-seedream-5.5-hc",
		},
		OriginModelName: "doubao-seedream-5.5",
		RelayMode:       relayconstant.RelayModeImagesGenerations,
	}
	converted, err := a.ConvertImageRequest(nil, info, dto.ImageRequest{
		Model:  "doubao-seedream-5.5-hc",
		Prompt: "画一只狗",
		Extra: map[string]json.RawMessage{
			"resolution": json.RawMessage(`"1K"`),
			"ratio":      json.RawMessage(`"1:1"`),
		},
		Images: json.RawMessage(`["https://example.com/ref1.png"]`),
	})
	if err != nil {
		t.Fatalf("ConvertImageRequest: %v", err)
	}
	body, ok := converted.(*SeedreamUpstreamRequest)
	if !ok || body.Model != "doubao-seedream-5.5" || body.Size != "1024x1024" {
		t.Fatalf("unexpected converted body: %#v", converted)
	}
	// 单张参考图按 string 发送，与火山/欢畅兼容格式一致
	if s, ok := body.Image.(string); !ok || s != "https://example.com/ref1.png" {
		t.Fatalf("expected reference image to be forwarded, got %#v", body.Image)
	}
	u, err := a.GetRequestURL(info)
	if err != nil || u != "https://ai-aigc.fzyinghe.com/v1/images/generations" {
		t.Fatalf("GetRequestURL = %s, err=%v", u, err)
	}

	// 非 Seedream 模型继续走 openai.Adaptor 原逻辑
	otherInfo := &relaycommon.RelayInfo{
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelBaseUrl: "https://ai-aigc.fzyinghe.com", UpstreamModelName: "gpt-image-2.5-flare"},
		OriginModelName: "gpt-image-2.5-flare",
		RelayMode:       relayconstant.RelayModeImagesGenerations,
	}
	otherReq, err := a.ConvertImageRequest(nil, otherInfo, dto.ImageRequest{Model: "gpt-image-2.5-flare", Prompt: "hi"})
	if err != nil {
		t.Fatalf("other ConvertImageRequest: %v", err)
	}
	if _, ok := otherReq.(dto.ImageRequest); !ok {
		t.Fatalf("non-seedream must delegate to openai adaptor, got %T", otherReq)
	}

	// 国外 yseeai 域名上的 Seedream 不接管
	overseasInfo := &relaycommon.RelayInfo{
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.yseeai.com", UpstreamModelName: "doubao-seedream-5.5"},
		OriginModelName: "doubao-seedream-5.5",
		RelayMode:       relayconstant.RelayModeImagesGenerations,
	}
	overseasReq, err := a.ConvertImageRequest(nil, overseasInfo, dto.ImageRequest{Model: "doubao-seedream-5.5", Prompt: "hi"})
	if err != nil {
		t.Fatalf("overseas ConvertImageRequest: %v", err)
	}
	if _, ok := overseasReq.(dto.ImageRequest); !ok {
		t.Fatalf("overseas seedream must delegate to fallback, got %T", overseasReq)
	}
}

func TestSyncAdaptorDoResponseKeepsRawAndAmount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil)

	upstreamBody := `{"model":"doubao-seedream-5.5","created":1787650740,"data":[{"url":"https://example.com/layer.png","size":"1024x1024","z_index":1,"bounding_box":{"absolute":[1,2,3,4]}}],"usage":{"input_images":1,"generated_images":1,"output_tokens":100,"total_tokens":100}}`
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(upstreamBody)),
		Header:     make(http.Header),
	}
	info := &relaycommon.RelayInfo{
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.fzyinghe.com"},
		OriginModelName: "doubao-seedream-5.5",
	}
	a := NewAdaptor(&openai.Adaptor{})
	usage, apiErr := a.DoResponse(c, resp, info)
	if apiErr != nil || usage == nil {
		t.Fatalf("DoResponse failed: %v", apiErr)
	}
	if c.Writer.Written() {
		t.Fatal("DoResponse must not write client response before billing settlement")
	}

	// 未结算前不暂存 amount 时不输出；结算后 WriteSyncImageClientResponse 输出原文+amount
	if !service.WriteSyncImageClientResponse(c, 10000) {
		t.Fatal("WriteSyncImageClientResponse should write cached raw response")
	}
	out := recorder.Body.String()
	var got map[string]any
	if err := common.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("unmarshal client output: %v", err)
	}
	if got["model"] != "doubao-seedream-5.5" {
		t.Fatalf("top-level model must be preserved: %s", out)
	}
	if _, ok := got["amount"]; !ok {
		t.Fatalf("amount missing: %s", out)
	}
	usageMap, ok := got["usage"].(map[string]any)
	if !ok || usageMap["generated_images"] != float64(1) || usageMap["input_images"] != float64(1) {
		t.Fatalf("usage fields lost: %s", out)
	}
}

func TestSyncAdaptorDoResponseRejectsErrorOrEmptyData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, body := range []string{
		`{"error":{"code":"InvalidParameter","message":"bad size"}}`,
		`{"data":[]}`,
	} {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
		info := &relaycommon.RelayInfo{
			ChannelMeta:     &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.fzyinghe.com"},
			OriginModelName: "doubao-seedream-5.5",
		}
		_, apiErr := NewAdaptor(&openai.Adaptor{}).DoResponse(c, resp, info)
		if apiErr == nil {
			t.Fatalf("expected NewAPIError for body: %s", body)
		}
		if c.Writer.Written() {
			t.Fatal("must not write success response to client on failure")
		}
	}
}

func TestWriteSyncImageClientResponseLegacyUnchanged(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	// 旧路径：只设置 KeepSyncImageClientResponse 且没有 raw key 时行为保持原样
	imgResp := &dto.ImageResponse{Created: 123}
	service.KeepSyncImageClientResponse(c, imgResp)
	if !service.WriteSyncImageClientResponse(c, 0) {
		t.Fatal("legacy path should write response")
	}
	var m map[string]json.RawMessage
	if err := common.Unmarshal(recorder.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["amount"]; !ok {
		t.Fatalf("legacy amount missing: %s", recorder.Body.String())
	}
}
