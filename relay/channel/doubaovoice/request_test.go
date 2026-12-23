package doubaovoice

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/dto"
	"github.com/gin-gonic/gin"
)

func TestBuildTTSRequestUsesOfficialFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := `{"model":"doubao-seed-tts-3.0","text":"你好","voice":"multi_female_tuanzi_v3_uranus_bigtts","language_code":"zh-CN","output_format":{"format":"mp3"},"voice_settings":{"speed":1.2},"input":"ignored","response_format":"pcm","speed":0.8,"instructions":["ignored"]}`
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/audio/speech", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	voiceID, format, raw, _, err := buildTTSRequest(c, dto.AudioRequest{
		Model: "doubao-seed-tts-3.0",
		Voice: "multi_female_tuanzi_v3_uranus_bigtts",
	}, ModelTTS30)
	if err != nil {
		t.Fatal(err)
	}
	if voiceID != "multi_female_tuanzi_v3_uranus_bigtts" || format != "mp3" {
		t.Fatalf("voice=%s format=%s", voiceID, format)
	}
	var got map[string]any
	if err = json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["text"] != "你好" || got["model_id"] != ModelTTS30 || got["language_code"] != "zh-CN" {
		t.Fatalf("unexpected body: %s", raw)
	}
	settings := got["voice_settings"].(map[string]any)
	if settings["speed"].(float64) != 1.2 {
		t.Fatalf("speed not mapped: %v", settings["speed"])
	}
}

func TestBuildTTSRequestIgnoresInputOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := `{"model":"doubao-seed-tts-3.0","input":"你好","voice":"multi_female_tuanzi_v3_uranus_bigtts"}`
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/audio/speech", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, _, _, _, err := buildTTSRequest(c, dto.AudioRequest{
		Model: "doubao-seed-tts-3.0",
		Input: "你好",
		Voice: "multi_female_tuanzi_v3_uranus_bigtts",
	}, ModelTTS30)
	if err == nil {
		t.Fatal("expected text or ssml to be required")
	}
}

func TestBuildTTSRequestLocksModelID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := `{"model":"doubao-seed-tts-3.0","text":"你好","voice":"multi_female_tuanzi_v3_uranus_bigtts","model_id":"other-model","voice_settings":{"instructions":["温柔自然"]},"enable_subtitle":true}`
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/audio/speech", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, _, raw, subtitle, err := buildTTSRequest(c, dto.AudioRequest{
		Model: "doubao-seed-tts-3.0",
		Voice: "multi_female_tuanzi_v3_uranus_bigtts",
	}, ModelTTS30)
	if err != nil {
		t.Fatal(err)
	}
	if !subtitle {
		t.Fatal("subtitle should be enabled")
	}
	var got map[string]any
	if err = json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["text"] != "你好" || got["model_id"] != ModelTTS30 {
		t.Fatalf("unexpected body: %s", raw)
	}
	settings := got["voice_settings"].(map[string]any)
	instructions := settings["instructions"].([]any)
	if len(instructions) != 1 || instructions[0] != "温柔自然" {
		t.Fatalf("instructions not mapped: %v", settings["instructions"])
	}
}

func TestSystemVoicesHavePreview(t *testing.T) {
	if len(SystemVoices) != 80 {
		t.Fatalf("voices=%d", len(SystemVoices))
	}
	for _, voice := range SystemVoices {
		if voice.VoiceType == "" || voice.Name == "" || voice.PreviewURL == "" || voice.Language == "" {
			t.Fatalf("incomplete voice: %+v", voice)
		}
	}
}

func TestRequestURLEscapesVoice(t *testing.T) {
	got, err := RequestURL("", "S_abc")
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultBase + "/api/v3/text-to-speech/S_abc/streaming"
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestDecodeAudioChunkAcceptsMissingPadding(t *testing.T) {
	got, err := decodeAudioChunk("YQ")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "a" {
		t.Fatalf("got %q", got)
	}
}
