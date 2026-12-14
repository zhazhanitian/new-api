package volcengine

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/dto"
)

func TestConvertSeedream55MapsResolution(t *testing.T) {
	req := dto.ImageRequest{
		Model:  "doubao-seedream-5.5",
		Prompt: "一只猫",
		Extra:  map[string]json.RawMessage{"resolution": json.RawMessage(`"2K"`), "ratio": json.RawMessage(`"1:1"`)},
	}
	got, err := ConvertToImageGenRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != "2048x2048" {
		t.Fatalf("size = %q", got.Size)
	}
}

func TestConvertDropsGuidanceScale(t *testing.T) {
	req := dto.ImageRequest{
		Model:       "doubao-seedream-5.0-pro",
		Prompt:      "一只猫",
		ExtraFields: json.RawMessage(`{"guidance_scale":3,"optimize_prompt_mode":"fast"}`),
	}
	got, err := ConvertToImageGenRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "guidance_scale") {
		t.Fatalf("guidance_scale forwarded: %s", body)
	}
	if got.OptimizePromptOptions == nil || got.OptimizePromptOptions.Mode != "fast" {
		t.Fatalf("optimize mode = %+v", got.OptimizePromptOptions)
	}
}

func TestConvertSeedreamLayerUsesTierSize(t *testing.T) {
	req := dto.ImageRequest{
		Model:       "doubao-seedream-5-5-261028",
		Image:       json.RawMessage(`"https://example.com/a.png"`),
		ExtraFields: json.RawMessage(`{"layer_decomposition":true,"layer_max_images":30,"text_recognition":true}`),
		Extra:       map[string]json.RawMessage{"resolution": json.RawMessage(`"1.5K"`)},
	}
	got, err := ConvertToImageGenRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != "1.5K" {
		t.Fatalf("size = %q", got.Size)
	}
	if got.LayerDecomposition == nil || !*got.LayerDecomposition {
		t.Fatal("layer_decomposition not set")
	}
	if got.LayerDecompositionOptions == nil || got.LayerDecompositionOptions.MaxImages == nil || *got.LayerDecompositionOptions.MaxImages != 30 {
		t.Fatalf("layer options = %+v", got.LayerDecompositionOptions)
	}
	if got.LayerDecompositionOptions.TextRecognition == nil || !*got.LayerDecompositionOptions.TextRecognition {
		t.Fatal("text_recognition not set")
	}
	body, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "layer_max_images") || strings.Contains(string(body), "optimize_prompt_mode") {
		t.Fatalf("public field leaked upstream: %s", body)
	}
}

func TestConvertSeedreamLayerDefaultsSizeAuto(t *testing.T) {
	req := dto.ImageRequest{
		Model:       "doubao-seedream-5.0-pro",
		Image:       json.RawMessage(`"https://example.com/a.png"`),
		ExtraFields: json.RawMessage(`{"layer_decomposition":true}`),
	}
	got, err := ConvertToImageGenRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != "auto" || got.LayerDecompositionOptions != nil {
		t.Fatalf("size=%q options=%+v", got.Size, got.LayerDecompositionOptions)
	}
}

func TestConvertSeedreamOptimizePromptMode(t *testing.T) {
	req := dto.ImageRequest{
		Model:       "doubao-seedream-4-0-250828",
		Prompt:      "一只猫",
		ExtraFields: json.RawMessage(`{"optimize_prompt_mode":"fast"}`),
	}
	got, err := ConvertToImageGenRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.OptimizePromptOptions == nil || got.OptimizePromptOptions.Mode != "fast" {
		t.Fatalf("mode = %+v", got.OptimizePromptOptions)
	}
}

func TestConvertSeedreamTransparentBackground(t *testing.T) {
	png := json.RawMessage(`"png"`)
	req := dto.ImageRequest{
		Model:        "doubao-seedream-5.0-flash",
		Prompt:       "一只猫",
		Image:        json.RawMessage(`"https://example.com/a.png"`),
		OutputFormat: png,
		ExtraFields:  json.RawMessage(`{"background":"transparent"}`),
	}
	got, err := ConvertToImageGenRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if got.Background == nil || *got.Background != "transparent" {
		t.Fatalf("background = %+v", got.Background)
	}
}

func TestConvertSeedreamRejectsUnsupportedCombinations(t *testing.T) {
	png := json.RawMessage(`"png"`)
	cases := []struct {
		name string
		req  dto.ImageRequest
		want string
	}{
		{
			name: "5.5 fast",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Prompt: "猫", ExtraFields: json.RawMessage(`{"optimize_prompt_mode":"fast"}`)},
			want: "must be standard",
		},
		{
			name: "flash fast",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.0-flash", Prompt: "猫", ExtraFields: json.RawMessage(`{"optimize_prompt_mode":"fast"}`)},
			want: "must be standard",
		},
		{
			name: "lite optimize",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.0-lite", Prompt: "猫", ExtraFields: json.RawMessage(`{"optimize_prompt_mode":"standard"}`)},
			want: "does not support",
		},
		{
			name: "pro auto background",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.0-pro", Prompt: "猫", ExtraFields: json.RawMessage(`{"background":"auto"}`)},
			want: "transparent or opaque",
		},
		{
			name: "jpeg transparent",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Prompt: "猫", OutputFormat: json.RawMessage(`"jpeg"`), ExtraFields: json.RawMessage(`{"background":"transparent"}`)},
			want: "png output_format",
		},
		{
			name: "pro transparent without image",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.0-pro", Prompt: "猫", OutputFormat: png, ExtraFields: json.RawMessage(`{"background":"transparent"}`)},
			want: "exactly one reference image",
		},
		{
			name: "layer pixel size",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Size: "2048x2048", Image: json.RawMessage(`"https://example.com/a.png"`), ExtraFields: json.RawMessage(`{"layer_decomposition":true}`)},
			want: "pixel size",
		},
		{
			name: "layer ratio",
			req: dto.ImageRequest{
				Model: "doubao-seedream-5.5", Image: json.RawMessage(`"https://example.com/a.png"`),
				Extra: map[string]json.RawMessage{"ratio": json.RawMessage(`"16:9"`)}, ExtraFields: json.RawMessage(`{"layer_decomposition":true}`),
			},
			want: "does not accept ratio",
		},
		{
			name: "layer max without switch",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Prompt: "猫", ExtraFields: json.RawMessage(`{"layer_max_images":10}`)},
			want: "require layer_decomposition",
		},
		{
			name: "layer max on pro",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.0-pro", Image: json.RawMessage(`"https://example.com/a.png"`), ExtraFields: json.RawMessage(`{"layer_decomposition":true,"layer_max_images":10}`)},
			want: "only supported by Seedream 5.5",
		},
		{
			name: "layer max range",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Image: json.RawMessage(`"https://example.com/a.png"`), ExtraFields: json.RawMessage(`{"layer_decomposition":true,"layer_max_images":1}`)},
			want: "between 2 and 100",
		},
		{
			name: "two images",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Image: json.RawMessage(`["https://example.com/a.png","https://example.com/b.png"]`), ExtraFields: json.RawMessage(`{"layer_decomposition":true}`)},
			want: "exactly one image",
		},
		{
			name: "background with layer",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Image: json.RawMessage(`"https://example.com/a.png"`), ExtraFields: json.RawMessage(`{"layer_decomposition":true,"background":"opaque"}`)},
			want: "does not accept background",
		},
		{
			name: "4.0 too many refs",
			req:  dto.ImageRequest{Model: "doubao-seedream-4-0-250828", Prompt: "猫", Image: json.RawMessage(`["1","2","3","4","5","6","7","8","9","10","11","12","13","14","15"]`)},
			want: "at most 14",
		},
		{
			name: "too many refs",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.0-flash", Prompt: "猫", Image: json.RawMessage(`["1","2","3","4","5","6","7","8","9","10","11"]`), ExtraFields: json.RawMessage(`{"background":"opaque"}`)},
			want: "at most 10",
		},
		{
			name: "group image",
			req: func() dto.ImageRequest {
				n := uint(2)
				return dto.ImageRequest{Model: "doubao-seedream-5-5-261028", Prompt: "猫", N: &n}
			}(),
			want: "only generates one image",
		},
		{
			name: "pixels too small",
			req:  dto.ImageRequest{Model: "doubao-seedream-5.5", Prompt: "猫", Size: "512x512"},
			want: "total pixels",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ConvertToImageGenRequest(tt.req)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want substring %q", err, tt.want)
			}
		})
	}
}
