package huanchang

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/stretchr/testify/require"
)

func TestBuildHappyWanReusesSharedVideoFields(t *testing.T) {
	seed := 7
	body, err := buildHappyWanRequest(relaycommon.TaskSubmitReq{
		Prompt:     "屋顶上的猫",
		Resolution: "720p",
		Ratio:      "16:9",
		Duration:   8,
		Seed:       &seed,
		Metadata: map[string]interface{}{
			"generate_audio":           true,
			"prompt_extend":            true,
			"omni_reference_task_type": "auto",
			"return_last_frame":        true,
			"output_format":            "mov",
			"watermark":                false,
		},
	}, "happywan")
	require.NoError(t, err)
	require.Equal(t, "happywan", body.Model)
	require.Equal(t, "720P", body.Parameters.Resolution)
	require.Equal(t, "16:9", body.Parameters.Ratio)
	require.Equal(t, 8, *body.Parameters.Duration)
	require.True(t, *body.Parameters.Audio)
	require.Equal(t, "auto", body.Parameters.ReferenceTaskType)
	require.True(t, *body.Parameters.ReturnLastFrame)
	require.Equal(t, "mov", body.Parameters.OutputFormat)
	require.False(t, *body.Parameters.Watermark)

	raw, err := json.Marshal(body)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "prompt_extend")
	require.NotContains(t, string(raw), "seed")
}

func TestBuildHappyWanEditRequiresAdaptiveAndSmartDuration(t *testing.T) {
	_, err := buildHappyWanRequest(relaycommon.TaskSubmitReq{
		Prompt:   "改成黏土风格",
		Ratio:    "16:9",
		Duration: 5,
		Metadata: map[string]interface{}{
			"omni_reference_task_type": "edit",
			"content": []interface{}{
				map[string]interface{}{
					"type":      "video_url",
					"role":      "reference_video",
					"video_url": map[string]interface{}{"url": "https://example.com/in.mp4"},
				},
			},
		},
	}, "happywan-prime")
	require.Error(t, err)
	require.Contains(t, err.Error(), "adaptive")

	body, err := buildHappyWanRequest(relaycommon.TaskSubmitReq{
		Prompt:   "向后延长",
		Ratio:    "adaptive",
		Duration: -1,
		Metadata: map[string]interface{}{
			"omni_reference_task_type": "extend",
			"content": []interface{}{
				map[string]interface{}{
					"type":      "video_url",
					"video_url": map[string]interface{}{"url": "https://example.com/in.mp4"},
				},
			},
		},
	}, "happywan")
	require.NoError(t, err)
	require.Equal(t, "extend", body.Parameters.ReferenceTaskType)
	require.Equal(t, "reference_video", body.Input.Media[0].Type)
	require.Equal(t, -1, *body.Parameters.Duration)
}

func TestBuildHappyWanRejectsFileAndAsset(t *testing.T) {
	_, err := buildHappyWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "按文档",
		Metadata: map[string]interface{}{
			"media": []interface{}{
				map[string]interface{}{"type": "file", "url": "https://example.com/a.pdf"},
			},
		},
	}, "happywan")
	require.Error(t, err)
	require.Contains(t, err.Error(), "文件")

	_, err = buildHappyWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "人像",
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"role":      "first_frame",
					"image_url": map[string]interface{}{"url": "asset://asset-20260724150000-abc12"},
				},
			},
		},
	}, "happywan")
	require.Error(t, err)
	require.Contains(t, err.Error(), "asset://")
}

func TestFetchHappyWanTaskUsesGenerationPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	service.InitHttpClient()

	a := &TaskAdaptor{}
	resp, err := a.FetchTask(server.URL, "secret", map[string]any{
		"task_id": "vg-2",
		"model":   "happywan-prime",
	}, "")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, "/video/generation/tasks/vg-2", gotPath)
}
