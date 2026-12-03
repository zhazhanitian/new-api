package jimeng

import (
	"context"
	"encoding/binary"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
)

func TestBuildAvatarPayloadOmniHuman(t *testing.T) {
	watermark := false
	req := &relaycommon.TaskSubmitReq{
		Prompt:    "人物口播",
		Watermark: &watermark,
		Images:    []string{"https://example.com/ignored.jpg"},
		Metadata: map[string]interface{}{
			"video_url": "https://example.com/loose.mp4",
			"content": []any{
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/face.jpg"}},
				map[string]any{"type": "audio_url", "audio_url": map[string]any{"url": "https://example.com/speech.mp3"}},
			},
		},
	}
	payload, err := buildAvatarPayload(ModelOmniHuman, req)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := common.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := common.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if body["req_key"] != reqKeyOmniHuman {
		t.Fatalf("req_key = %v", body["req_key"])
	}
	if body["audio_url"] != "https://example.com/speech.mp3" {
		t.Fatalf("audio_url = %v", body["audio_url"])
	}
	if body["prompt"] != "人物口播" {
		t.Fatalf("prompt = %v", body["prompt"])
	}
	if body["enable_watermark"] != false {
		t.Fatalf("enable_watermark = %v", body["enable_watermark"])
	}
	if _, ok := body["video_url"]; ok {
		t.Fatal("loose video_url was merged")
	}
	if _, ok := body["seed"]; ok {
		t.Fatal("seed should be omitted")
	}
	if _, ok := body["frames"]; ok {
		t.Fatal("frames should be omitted")
	}
	images, _ := body["image_urls"].([]any)
	if len(images) != 1 || images[0] != "https://example.com/face.jpg" {
		t.Fatalf("image_urls = %#v", body["image_urls"])
	}
}

func TestBuildAvatarPayloadOmitsUnsetFields(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Metadata: map[string]interface{}{
			"content": []any{
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/person.jpg"}},
				map[string]any{"type": "video_url", "video_url": map[string]any{"url": "https://example.com/motion.mp4"}},
			},
		},
	}
	payload, err := buildAvatarPayload(ModelDreamActor, req)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := common.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := common.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["cut_result_first_second_switch"]; ok {
		t.Fatal("cut switch should be omitted when unset")
	}
	if _, ok := body["prompt"]; ok {
		t.Fatal("prompt should be omitted")
	}
	if body["video_url"] != "https://example.com/motion.mp4" {
		t.Fatalf("video_url = %v", body["video_url"])
	}
}

func TestBuildAvatarPayloadPassesCutSwitch(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Metadata: map[string]interface{}{
			"cut_first_second": false,
			"content": []any{
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/person.jpg"}},
				map[string]any{"type": "video_url", "video_url": map[string]any{"url": "https://example.com/motion.mp4"}},
			},
		},
	}
	payload, err := buildAvatarPayload(ModelDreamActor, req)
	if err != nil {
		t.Fatal(err)
	}
	if payload.CutResultFirstSecondSwitch == nil || *payload.CutResultFirstSecondSwitch {
		t.Fatalf("cut switch = %#v", payload.CutResultFirstSecondSwitch)
	}
}

func TestAvatarRequiresOfficialContent(t *testing.T) {
	req := &relaycommon.TaskSubmitReq{
		Images: []string{"https://example.com/face.jpg"},
		Metadata: map[string]interface{}{
			"content": []any{
				map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/face.jpg"}},
			},
		},
	}
	if _, err := buildAvatarPayload(ModelOmniHuman, req); err == nil {
		t.Fatal("missing audio should fail")
	}
	req.Metadata["content"] = []any{
		map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/a.jpg"}},
		map[string]any{"type": "image_url", "image_url": map[string]any{"url": "https://example.com/b.jpg"}},
		map[string]any{"type": "audio_url", "audio_url": map[string]any{"url": "https://example.com/speech.mp3"}},
	}
	if _, err := buildAvatarPayload(ModelOmniHuman, req); err == nil {
		t.Fatal("two images should fail")
	}
}

func TestResolveAvatarDuration(t *testing.T) {
	orig := probeMediaDuration
	t.Cleanup(func() { probeMediaDuration = orig })

	probeMediaDuration = func(context.Context, string) (float64, error) {
		return 12.5, nil
	}
	seconds, err := resolveAvatarDuration(context.Background(), ModelOmniHuman, "https://example.com/speech.mp3")
	if err != nil || seconds != 12.5 {
		t.Fatalf("probed duration = %v, %v", seconds, err)
	}

	probeMediaDuration = func(context.Context, string) (float64, error) {
		return 300, nil
	}
	if _, err := resolveAvatarDuration(context.Background(), ModelOmniHuman, "https://example.com/speech.mp3"); err == nil {
		t.Fatal("300s audio should be rejected")
	}

	probeMediaDuration = func(context.Context, string) (float64, error) {
		return 0, errors.New("unsupported")
	}
	if _, err := resolveAvatarDuration(context.Background(), ModelOmniHuman, "https://example.com/speech.mp3"); err == nil {
		t.Fatal("unreadable mp3 should be rejected")
	}

	seconds, err = resolveAvatarDuration(context.Background(), ModelDreamActor, "https://example.com/motion.webm")
	if err != nil || seconds != actorMaxVideoSeconds {
		t.Fatalf("webm fallback = %v, %v", seconds, err)
	}
}

func TestValidateAvatarRequestSetsBillingDuration(t *testing.T) {
	orig := probeMediaDuration
	t.Cleanup(func() { probeMediaDuration = orig })
	probeMediaDuration = func(context.Context, string) (float64, error) {
		return 8.25, nil
	}

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	body := `{
		"model":"jimeng-omnihuman-2.0",
		"prompt":"口播",
		"metadata":{"content":[
			{"type":"image_url","image_url":{"url":"https://example.com/face.jpg"}},
			{"type":"audio_url","audio_url":{"url":"https://example.com/speech.mp3"}}
		]}
	}`
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/video/generations", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	info := &relaycommon.RelayInfo{OriginModelName: ModelOmniHuman}
	if taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info); taskErr != nil {
		t.Fatal(taskErr.Error)
	}
	if info.BilledDurationSec != 8.25 {
		t.Fatalf("billed duration = %v", info.BilledDurationSec)
	}
	var billed map[string]any
	if err := common.Unmarshal(info.BillingRequestInput.Body, &billed); err != nil {
		t.Fatal(err)
	}
	if billed["duration"] != 8.25 {
		t.Fatalf("billing duration = %v", billed["duration"])
	}
	adaptor := &TaskAdaptor{}
	req, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := adaptor.convertToRequestPayload(&req, info)
	if err != nil {
		t.Fatal(err)
	}
	avatar, ok := payload.(*avatarPayload)
	if !ok || avatar.ReqKey != reqKeyOmniHuman {
		t.Fatalf("payload = %#v", payload)
	}
	if info.UpstreamModelName != reqKeyOmniHuman {
		t.Fatalf("upstream model = %s", info.UpstreamModelName)
	}
}

func TestParseTaskResultGenerating(t *testing.T) {
	raw := []byte(`{"code":10000,"data":{"status":"generating","video_url":""}}`)
	result, err := (&TaskAdaptor{}).ParseTaskResult(raw)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != model.TaskStatusInProgress {
		t.Fatalf("status = %s", result.Status)
	}
}

func TestFetchReqKey(t *testing.T) {
	if got := fetchReqKey(map[string]any{"req_key": reqKeyDreamActor}); got != reqKeyDreamActor {
		t.Fatalf("req_key = %s", got)
	}
	if got := fetchReqKey(map[string]any{"req_key": "jimeng_v30"}); got != defaultJimengReqKey {
		t.Fatalf("old req_key = %s", got)
	}
}

func TestAdjustAvatarBilling(t *testing.T) {
	orig := probeMediaDuration
	t.Cleanup(func() { probeMediaDuration = orig })

	omniData := []byte(`{"code":10000,"data":{"status":"done","resp_data":"{\"video_meta\":{\"Duration\":6.016}}"}}`)
	omniTask := &model.Task{
		Quota: 100000,
		Data:  omniData,
	}
	omniTask.Properties.OriginModelName = ModelOmniHuman
	omniTask.PrivateData.BillingContext = &model.TaskBillingContext{BilledDurationSec: 10}
	if got := adjustAvatarBilling(omniTask, nil); got != 60160 {
		t.Fatalf("omni quota = %d", got)
	}

	probeMediaDuration = func(context.Context, string) (float64, error) {
		return 9, nil
	}
	actorTask := &model.Task{
		Quota: 30000,
		Data:  []byte(`{"code":10000,"data":{"status":"done","video_url":"https://example.com/out.mp4"}}`),
	}
	actorTask.Properties.OriginModelName = ModelDreamActor
	actorTask.PrivateData.BillingContext = &model.TaskBillingContext{BilledDurationSec: 30}
	if got := adjustAvatarBilling(actorTask, nil); got != 9000 {
		t.Fatalf("actor quota = %d", got)
	}

	probeMediaDuration = func(context.Context, string) (float64, error) {
		return 0, errors.New("unreadable")
	}
	if got := adjustAvatarBilling(actorTask, nil); got != 0 {
		t.Fatalf("unreadable result should keep precharge, got %d", got)
	}
}

func TestProbeMediaDurationWithoutExtension(t *testing.T) {
	wav := wavBytes(8000, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/objects/audio":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(wav)
		case "/objects/named":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", `attachment; filename="speech.wav"`)
			_, _ = w.Write(wav)
		case "/objects/webm":
			w.Header().Set("Content-Type", "video/webm")
			_, _ = w.Write([]byte{0x1A, 0x45, 0xDF, 0xA3})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	seconds, err := probeMediaDurationHTTP(context.Background(), server.URL+"/objects/audio")
	if err != nil || seconds < 0.9 || seconds > 1.1 {
		t.Fatalf("sniffed wav duration = %v, %v", seconds, err)
	}
	seconds, err = probeMediaDurationHTTP(context.Background(), server.URL+"/objects/named")
	if err != nil || seconds < 0.9 || seconds > 1.1 {
		t.Fatalf("named wav duration = %v, %v", seconds, err)
	}
	seconds, err = resolveAvatarDuration(context.Background(), ModelDreamActor, server.URL+"/objects/webm")
	if err != nil || seconds != actorMaxVideoSeconds {
		t.Fatalf("extensionless webm fallback = %v, %v", seconds, err)
	}
}

func wavBytes(sampleRate, seconds int) []byte {
	dataSize := sampleRate * seconds
	buf := make([]byte, 44+dataSize)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataSize))
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1)
	binary.LittleEndian.PutUint16(buf[22:], 1)
	binary.LittleEndian.PutUint32(buf[24:], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:], uint32(sampleRate))
	binary.LittleEndian.PutUint16(buf[32:], 1)
	binary.LittleEndian.PutUint16(buf[34:], 8)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataSize))
	return buf
}
