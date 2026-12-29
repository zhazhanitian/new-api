package huanchang

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
)

func boolPtr(b bool) *bool { return &b }

func elevenURLs() []string {
	urls := make([]string, 11)
	for i := range urls {
		urls[i] = "https://example.com/ref.png"
	}
	return urls
}

func TestSeedreamUpstreamModel(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"doubao-seedream-5.5", "doubao-seedream-5.5", true},
		{"doubao-seedream-5.5-hc", "doubao-seedream-5.5", true},
		{" doubao-seedream-5.0-pro-hc ", "doubao-seedream-5.0-pro", true},
		{"doubao-seedream-5.0-flash", "doubao-seedream-5.0-flash", true},
		{"doubao-seedream-5.0-lite", "", false},
		{"doubao-seedream-5-5-261028", "", false},
		{"doubao-seedream-5.0", "", false},
		{"doubao-seedance-2.0", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		got, ok := SeedreamUpstreamModel(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("SeedreamUpstreamModel(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestSeedreamModelFromBase(t *testing.T) {
	for _, domestic := range []string{"https://api-aigc.fzyinghe.com", "https://ai-aigc.fzyinghe.com", "https://ai-aigc.fzyinghe.com/"} {
		if _, ok := SeedreamModelFromBase(domestic, "doubao-seedream-5.5-hc"); !ok {
			t.Fatalf("domestic base url %s should handle seedream", domestic)
		}
	}
	for _, overseas := range []string{"https://api-aigc.yseeai.com", "https://api-aigc.yseeai.com/", "https://www.yseeai.com"} {
		if _, ok := SeedreamModelFromBase(overseas, "doubao-seedream-5.5"); ok {
			t.Fatalf("overseas base %s must not handle domestic seedream", overseas)
		}
	}
}

func TestSeedreamRequestURL(t *testing.T) {
	cases := map[string]string{
		"https://api-aigc.fzyinghe.com":    "https://ai-aigc.fzyinghe.com/v1/images/generations",
		"https://api-aigc.fzyinghe.com/":   "https://ai-aigc.fzyinghe.com/v1/images/generations",
		"":                                 "https://ai-aigc.fzyinghe.com/v1/images/generations",
		"https://ai-aigc.fzyinghe.com":     "https://ai-aigc.fzyinghe.com/v1/images/generations",
		"https://proxy.example.com/custom": "https://proxy.example.com/custom/v1/images/generations",
	}
	for in, want := range cases {
		if got := SeedreamRequestURL(in); got != want {
			t.Fatalf("SeedreamRequestURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func marshalMap(t *testing.T, v any) map[string]json.RawMessage {
	t.Helper()
	data, err := common.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var m map[string]json.RawMessage
	if err := common.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal map: %v", err)
	}
	return m
}

func TestBuildSeedreamRequestGenerate(t *testing.T) {
	in := SeedreamInput{
		Model:  "doubao-seedream-5.5-hc",
		Prompt: "一只猫",
	}
	body, err := BuildSeedreamRequest(in)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if body.Model != "doubao-seedream-5.5" || body.Size != "2048x2048" {
		t.Fatalf("unexpected model/size: %+v", body)
	}
	m := marshalMap(t, body)
	for _, forbidden := range []string{
		"resolution", "ratio", "extra_fields", "n", "quality", "style", "seed", "guidance_scale",
		"sequential_image_generation", "sequential_image_generation_options",
		"watermark", "background", "layer_decomposition", "layer_decomposition_options", "optimize_prompt_options",
	} {
		if _, ok := m[forbidden]; ok {
			t.Fatalf("upstream body must not contain %q: %v", forbidden, m)
		}
	}
}

func TestBuildSeedreamRequestResolutionRatioAndExtras(t *testing.T) {
	in := SeedreamInput{
		Model:        "doubao-seedream-5.5",
		Prompt:       "海报",
		Resolution:   "1K",
		Ratio:        "16:9",
		OutputFormat: "PNG",
		Watermark:    boolPtr(false),
		Extra:        json.RawMessage(`{"optimize_prompt_mode":"standard","background":"transparent","guidance_scale":7}`),
	}
	body, err := BuildSeedreamRequest(in)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if body.Size != "1424x800" {
		t.Fatalf("size = %q, want 1424x800", body.Size)
	}
	if body.OutputFormat != "png" {
		t.Fatalf("output_format = %q, want png", body.OutputFormat)
	}
	m := marshalMap(t, body)
	if string(m["watermark"]) != "false" {
		t.Fatalf("watermark=false must be preserved, got %s", string(m["watermark"]))
	}
	if string(m["background"]) != `"transparent"` {
		t.Fatalf("background = %s", string(m["background"]))
	}
	if _, ok := m["guidance_scale"]; ok {
		t.Fatal("guidance_scale must be dropped")
	}
}

func TestBuildSeedreamRequestLayerDecomposition(t *testing.T) {
	in := SeedreamInput{
		Model:  "doubao-seedream-5.5",
		Images: []string{"https://example.com/ref.png"},
		Extra:  json.RawMessage(`{"layer_decomposition":true,"layer_max_images":30,"text_recognition":true,"layer_decomposition_options":{"max_images":2}}`),
	}
	body, err := BuildSeedreamRequest(in)
	if err != nil {
		t.Fatalf("layer build: %v", err)
	}
	if body.Size != "auto" {
		t.Fatalf("layer default size = %q, want auto", body.Size)
	}
	if body.Prompt != "" {
		t.Fatalf("layer prompt should be omitted when empty, got %q", body.Prompt)
	}
	if body.LayerDecompositionOptions == nil || body.LayerDecompositionOptions.MaxImages == nil || *body.LayerDecompositionOptions.MaxImages != 30 {
		t.Fatalf("layer options mismatch: %+v", body.LayerDecompositionOptions)
	}
	if body.LayerDecompositionOptions.TextRecognition == nil || !*body.LayerDecompositionOptions.TextRecognition {
		t.Fatal("text_recognition should be true")
	}

	in.Resolution = "1.5K"
	body, err = BuildSeedreamRequest(in)
	if err != nil || body.Size != "1.5K" {
		t.Fatalf("layer with resolution 1.5K: size=%v err=%v", body, err)
	}

	// 调用方直接写嵌套 layer_decomposition_options 不应生效，只认扁平 extra_fields。
	in.Extra = json.RawMessage(`{"layer_decomposition":true,"layer_decomposition_options":{"max_images":5}}`)
	body, err = BuildSeedreamRequest(in)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if body.LayerDecompositionOptions != nil {
		t.Fatalf("nested caller options must be ignored, got %+v", body.LayerDecompositionOptions)
	}
}

func TestBuildSeedreamRequestRejections(t *testing.T) {
	cases := []struct {
		name string
		in   SeedreamInput
	}{
		{"empty prompt non-layer", SeedreamInput{Model: "doubao-seedream-5.5", Prompt: "  "}},
		{"pro optimize fast ok on 5.5 rejected", SeedreamInput{Model: "doubao-seedream-5.5", Prompt: "x", Extra: json.RawMessage(`{"optimize_prompt_mode":"fast"}`)}},
		{"pro background auto rejected", SeedreamInput{Model: "doubao-seedream-5.0-pro", Prompt: "x", Extra: json.RawMessage(`{"background":"auto"}`)}},
		{"transparent jpeg rejected", SeedreamInput{Model: "doubao-seedream-5.5", Prompt: "x", OutputFormat: "jpeg", Extra: json.RawMessage(`{"background":"transparent"}`)}},
		{"pro transparent default format rejected", SeedreamInput{Model: "doubao-seedream-5.0-pro", Prompt: "x", Images: []string{"https://a.png"}, Extra: json.RawMessage(`{"background":"transparent"}`)}},
		{"pro transparent t2i rejected", SeedreamInput{Model: "doubao-seedream-5.0-pro", Prompt: "x", OutputFormat: "png", Extra: json.RawMessage(`{"background":"transparent"}`)}},
		{"layer with background", SeedreamInput{Model: "doubao-seedream-5.5", Images: []string{"https://a.png"}, Extra: json.RawMessage(`{"layer_decomposition":true,"background":"opaque"}`)}},
		{"layer with pixel size", SeedreamInput{Model: "doubao-seedream-5.5", Size: "2048x2048", Images: []string{"https://a.png"}, Extra: json.RawMessage(`{"layer_decomposition":true}`)}},
		{"layer with ratio", SeedreamInput{Model: "doubao-seedream-5.5", Ratio: "16:9", Images: []string{"https://a.png"}, Extra: json.RawMessage(`{"layer_decomposition":true}`)}},
		{"layer without image", SeedreamInput{Model: "doubao-seedream-5.5", Extra: json.RawMessage(`{"layer_decomposition":true}`)}},
		{"layer with two images", SeedreamInput{Model: "doubao-seedream-5.5", Images: []string{"https://a.png", "https://b.png"}, Extra: json.RawMessage(`{"layer_decomposition":true}`)}},
		{"pro layer_max_images rejected", SeedreamInput{Model: "doubao-seedream-5.0-pro", Images: []string{"https://a.png"}, Extra: json.RawMessage(`{"layer_decomposition":true,"layer_max_images":10}`)}},
		{"layer_max_images out of range low", SeedreamInput{Model: "doubao-seedream-5.5", Images: []string{"https://a.png"}, Extra: json.RawMessage(`{"layer_decomposition":true,"layer_max_images":1}`)}},
		{"layer_max_images out of range high", SeedreamInput{Model: "doubao-seedream-5.5", Images: []string{"https://a.png"}, Extra: json.RawMessage(`{"layer_decomposition":true,"layer_max_images":101}`)}},
		{"n greater than 1", SeedreamInput{Model: "doubao-seedream-5.0-flash", Prompt: "x", N: 2}},
		{"too many ref images", SeedreamInput{Model: "doubao-seedream-5.5", Prompt: "x", Images: elevenURLs(), Extra: json.RawMessage(`{}`)}},
		{"pixel size below min", SeedreamInput{Model: "doubao-seedream-5.0-pro", Prompt: "x", Size: "500x500"}},
		{"unmapped custom ratio without size", SeedreamInput{Model: "doubao-seedream-5.5", Prompt: "x", Ratio: "5:4"}},
		{"unsupported model", SeedreamInput{Model: "doubao-seedream-5.0-lite", Prompt: "x"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := BuildSeedreamRequest(tc.in); err == nil {
				t.Fatalf("expected error for %+v", tc.in)
			}
		})
	}

	okCase := SeedreamInput{
		Model:  "doubao-seedream-5.0-pro",
		Prompt: "x",
		Extra:  json.RawMessage(`{"optimize_prompt_mode":"fast"}`),
	}
	body, err := BuildSeedreamRequest(okCase)
	if err != nil || body.OptimizePromptOptions == nil || body.OptimizePromptOptions.Mode != "fast" {
		t.Fatalf("pro optimize_prompt_mode fast should pass: %+v err=%v", body, err)
	}
}

func TestParseSeedreamResponse(t *testing.T) {
	raw := `{
		"model":"doubao-seedream-5.5","created":1787650740,
		"data":[{"url":"https://example.com/bg.png","size":"2048x2048","output_format":"png","z_index":0,"name":"底图"}],
		"usage":{"input_images":1,"generated_images":1,"output_tokens":16384,"total_tokens":16384}
	}`
	res, err := ParseSeedreamResponse([]byte(raw))
	if err != nil || len(res.URLs) != 1 || res.FirstResult != "https://example.com/bg.png" || res.TotalTokens != 16384 {
		t.Fatalf("unexpected result: %+v err=%v", res, err)
	}

	errCases := []string{
		`{"model":"doubao-seedream-5.5","created":1,"data":[],"error":{"code":"LayerFailed","message":"layer 2 failed"}}`,
		`{"model":"doubao-seedream-5.5","created":1,"data":[]}`,
		`{"data":[{"url":"","b64_json":""}]}`,
		`{"code":404,"data":null,"msg":"请求地址不存在"}`,
		`not json`,
	}
	for _, body := range errCases {
		if _, err := ParseSeedreamResponse([]byte(body)); err == nil {
			t.Fatalf("expected error for body: %s", body)
		}
	}
	if _, err := ParseSeedreamResponse([]byte(`{"code":404,"data":null,"msg":"请求地址不存在"}`)); err == nil || !strings.Contains(err.Error(), "请求地址不存在") {
		t.Fatalf("business code error message must surface upstream msg, got: %v", err)
	}

	b64, err := ParseSeedreamResponse([]byte(`{"data":[{"b64_json":"AAAA","output_format":"jpeg"}]}`))
	if err != nil || !strings.HasPrefix(b64.FirstResult, "data:image/jpeg;base64,") {
		t.Fatalf("b64 fallback mismatch: %+v err=%v", b64, err)
	}
}
