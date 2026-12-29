package huanchang

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/gin-gonic/gin"
)

func TestHuanchangTaskSeedreamInterfaceAndBackgroundDetection(t *testing.T) {
	var a channel.TaskAdaptor = &TaskAdaptor{}
	bg, ok := a.(channel.BackgroundTaskAdaptor)
	if !ok {
		t.Fatal("huanchang TaskAdaptor must implement channel.BackgroundTaskAdaptor")
	}
	a.Init(&relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.fzyinghe.com"},
	})
	for _, name := range []string{
		"doubao-seedream-5.5", "doubao-seedream-5.5-hc",
		"doubao-seedream-5.0-pro", "doubao-seedream-5.0-pro-hc",
		"doubao-seedream-5.0-flash", "doubao-seedream-5.0-flash-hc",
	} {
		if !bg.IsBackgroundSubmit(name) {
			t.Fatalf("expected IsBackgroundSubmit true for %s", name)
		}
	}
	for _, name := range []string{
		"doubao-seedance-2.0", "doubao-seedance-2.0-hc",
		"wan3.0-video", "kling-video-3.0", "gpt-image-2.5-flare", "gpt-image-2.5-flare-hc",
		"doubao-seedream-5.0-lite", "doubao-seedream-5-5-261028",
	} {
		if bg.IsBackgroundSubmit(name) {
			t.Fatalf("expected IsBackgroundSubmit false for %s", name)
		}
	}

	overseas := &TaskAdaptor{}
	overseas.Init(&relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.yseeai.com"},
	})
	if overseas.IsBackgroundSubmit("doubao-seedream-5.5") {
		t.Fatal("overseas channel must not treat seedream as background task")
	}
}

func TestHuanchangTaskSeedreamValidateV2AndLayerEmptyPrompt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v2/image-tasks", nil)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("relay_mode", relayconstant.RelayModeImageTaskSubmit)
	body := []byte(`{
		"model":"doubao-seedream-5.5",
		"image":"https://example.com/ref.png",
		"extra_fields":{"layer_decomposition":true,"layer_max_images":20}
	}`)
	if err := common.ReplaceRequestBody(c, body); err != nil {
		t.Fatal(err)
	}
	info := &relaycommon.RelayInfo{
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.fzyinghe.com", UpstreamModelName: "doubao-seedream-5.5"},
		TaskRelayInfo:   &relaycommon.TaskRelayInfo{},
		OriginModelName: "doubao-seedream-5.5",
	}
	a := &TaskAdaptor{}
	a.Init(info)
	if taskErr := a.ValidateRequestAndSetAction(c, info); taskErr != nil {
		t.Fatalf("validate seedream layer task failed: %+v", taskErr)
	}
	if info.Action != constant.TaskActionImageGenerate {
		t.Fatalf("action = %q, want %q", info.Action, constant.TaskActionImageGenerate)
	}
	req, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		t.Fatal(err)
	}
	if req.Metadata["layer_decomposition"] != true {
		t.Fatalf("metadata must carry extra_fields for layer split, got %+v", req.Metadata)
	}

	// 普通生图空 prompt 必须拒绝
	c2, _ := gin.CreateTestContext(httptest.NewRecorder())
	c2.Request = httptest.NewRequest(http.MethodPost, "/v2/image-tasks", nil)
	c2.Request.Header.Set("Content-Type", "application/json")
	c2.Set("relay_mode", relayconstant.RelayModeImageTaskSubmit)
	if err := common.ReplaceRequestBody(c2, []byte(`{"model":"doubao-seedream-5.5","size":"2048x2048"}`)); err != nil {
		t.Fatal(err)
	}
	info2 := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.fzyinghe.com"}, TaskRelayInfo: &relaycommon.TaskRelayInfo{}}
	if taskErr := a.ValidateRequestAndSetAction(c2, info2); taskErr == nil {
		t.Fatal("expected error for missing prompt on normal generation")
	}

	// 视频模型不能被 Seedream 分支抢走
	c3, _ := gin.CreateTestContext(httptest.NewRecorder())
	c3.Request = httptest.NewRequest(http.MethodPost, "/v1/image-tasks/submit", nil)
	c3.Request.Header.Set("Content-Type", "application/json")
	c3.Set("relay_mode", relayconstant.RelayModeVideoSubmit)
	if err := common.ReplaceRequestBody(c3, []byte(`{"model":"doubao-seedance-2.0","prompt":"a cat"}`)); err != nil {
		t.Fatal(err)
	}
	c3.Set("original_model", "doubao-seedance-2.0")
	info3 := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: "https://api-aigc.fzyinghe.com"}, TaskRelayInfo: &relaycommon.TaskRelayInfo{}}
	if taskErr := a.ValidateRequestAndSetAction(c3, info3); taskErr != nil {
		t.Fatalf("video validate failed: %+v", taskErr)
	}
	if info3.Action != constant.TaskActionGenerate {
		t.Fatalf("video action changed: %s", info3.Action)
	}
}

func TestHuanchangTaskFetchTaskGuardsLocalBackgroundTask(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"taskId":"x","status":"queued"}}`))
	}))
	defer server.Close()

	a := &TaskAdaptor{}
	// Seedream + task_ 前缀：不发任何上游请求，直接返回 error
	resp, err := a.FetchTask(server.URL, "sk", map[string]any{
		"task_id": "task_0123456789abcdef",
		"model":   "doubao-seedream-5.5",
		"req_key": "doubao-seedream-5.5-hc",
	}, "")
	if err == nil {
		if resp != nil {
			_ = resp.Body.Close()
		}
		t.Fatal("FetchTask should return error for local background task")
	}
	if atomic.LoadInt32(&calls) != 0 {
		t.Fatalf("no upstream HTTP call expected, got %d", calls)
	}

	// 真实视频任务查询不受影响
	resp, err = a.FetchTask(server.URL, "sk", map[string]any{
		"task_id": "01234567-89ab-cdef-0123-456789abcdef",
		"model":   "doubao-seedance-2.0",
		"req_key": "doubao-seedance-2.0-hc",
	}, "")
	if err != nil {
		t.Fatalf("video FetchTask failed: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("video FetchTask should make 1 upstream call, got %d", calls)
	}
}

func TestHuanchangTaskExecuteBackgroundTask(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"model":"doubao-seedream-5.5","created":1787650740,
			"data":[
				{"url":"https://example.com/bg.png","size":"2048x2048","z_index":0,"name":"底图"},
				{"url":"https://example.com/l1.png","size":"512x512","z_index":1,"name":"图层1"}
			],
			"usage":{"input_images":1,"generated_images":2,"output_tokens":20480,"total_tokens":20480}
		}`))
	}))
	defer server.Close()

	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: server.URL, ApiKey: "sk-upstream"},
	})
	falseVal := false
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl:    server.URL,
			ApiKey:            "sk-upstream",
			UpstreamModelName: "doubao-seedream-5.5-hc",
		},
		OriginModelName: "doubao-seedream-5.5",
		TaskRelayInfo: &relaycommon.TaskRelayInfo{
			BackgroundTaskReq: &relaycommon.TaskSubmitReq{
				Model:        "doubao-seedream-5.5",
				Image:        "https://example.com/ref.png",
				OutputFormat: "png",
				Watermark:    &falseVal,
				Metadata:     map[string]interface{}{"layer_decomposition": true, "layer_max_images": float64(5)},
			},
		},
	}

	resultURL, rawBody, err := a.ExecuteBackgroundTask(info)
	if err != nil {
		t.Fatalf("ExecuteBackgroundTask failed: %v", err)
	}
	if resultURL != "https://example.com/bg.png" || len(rawBody) == 0 {
		t.Fatalf("unexpected result: url=%s bodyLen=%d", resultURL, len(rawBody))
	}
	if gotPath != "/v1/images/generations" || gotAuth != "Bearer sk-upstream" {
		t.Fatalf("unexpected upstream request: path=%s auth=%s", gotPath, gotAuth)
	}
	var upstream map[string]json.RawMessage
	if err := common.Unmarshal(gotBody, &upstream); err != nil {
		t.Fatal(err)
	}
	if string(upstream["model"]) != `"doubao-seedream-5.5"` {
		t.Fatalf("upstream model must strip -hc, got %s", string(upstream["model"]))
	}
	if string(upstream["size"]) != `"auto"` {
		t.Fatalf("layer size should be auto when no resolution, got %s", string(upstream["size"]))
	}
	if string(upstream["watermark"]) != "false" {
		t.Fatalf("watermark=false must be preserved, got %s", string(upstream["watermark"]))
	}
	for _, forbidden := range []string{"resolution", "ratio", "extra_fields", "metadata", "n"} {
		if _, ok := upstream[forbidden]; ok {
			t.Fatalf("upstream body must not contain %s: %s", forbidden, string(gotBody))
		}
	}
	if !strings.Contains(string(upstream["layer_decomposition_options"]), `"max_images":5`) {
		t.Fatalf("layer_max_images should map to max_images: %s", string(upstream["layer_decomposition_options"]))
	}

	// 拆层传 resolution 档位时，档位写入 size 发给欢畅
	info.BackgroundTaskReq.Resolution = "2K"
	if _, _, err := a.ExecuteBackgroundTask(info); err != nil {
		t.Fatalf("second ExecuteBackgroundTask failed: %v", err)
	}
	var upstreamWithRes map[string]json.RawMessage
	if err := common.Unmarshal(gotBody, &upstreamWithRes); err != nil {
		t.Fatal(err)
	}
	if string(upstreamWithRes["size"]) != `"2K"` {
		t.Fatalf("layer size with resolution 2K should be 2K, got %s", string(upstreamWithRes["size"]))
	}

	// 上游失败时必须返回 err，让 RunBackgroundTask 走退款
	failServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"BadRequest","message":"invalid image"}}`))
	}))
	defer failServer.Close()

	infoFail := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{ChannelBaseUrl: failServer.URL, ApiKey: "sk", UpstreamModelName: "doubao-seedream-5.5-hc"},
		TaskRelayInfo: &relaycommon.TaskRelayInfo{
			BackgroundTaskReq: &relaycommon.TaskSubmitReq{Model: "doubao-seedream-5.5", Prompt: "test"},
		},
	}
	if _, _, err := a.ExecuteBackgroundTask(infoFail); err == nil {
		t.Fatal("expected error when upstream returns 400")
	}
}
