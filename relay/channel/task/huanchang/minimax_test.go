package huanchang

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBuildMiniMaxFirstFrameAndDropsUnusedFields(t *testing.T) {
	seed := 3
	watermark := true
	body, err := buildMiniMaxRequest(relaycommon.TaskSubmitReq{
		Prompt:     "一只白色机械狐狸在未来城市街道上奔跑",
		Resolution: "2k",
		Ratio:      "16:9",
		Duration:   5,
		Seed:       &seed,
		Watermark:  &watermark,
		Metadata: map[string]interface{}{
			"prompt_extend":   true,
			"negative_prompt": "模糊",
			"enhance_switch":  "Enabled",
			"generate_audio":  true,
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"role":      "first_frame",
					"image_url": map[string]interface{}{"url": "https://example.com/input.png"},
				},
			},
		},
	}, "hailuo-video-h3")
	require.NoError(t, err)
	require.Equal(t, "MiniMax-H3", body.Model)
	require.Equal(t, "2K", body.Resolution)
	require.Equal(t, 5, body.Duration)
	require.Empty(t, body.Ratio)
	require.True(t, *body.AigcWatermark)
	require.Equal(t, "text", body.Content[0].Type)
	require.Equal(t, "first_frame", body.Content[1].Role)
	require.Equal(t, "https://example.com/input.png", body.Content[1].ImageURL.URL)

	raw, err := json.Marshal(body)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "prompt_extend")
	require.NotContains(t, string(raw), "seed")
	require.NotContains(t, string(raw), "negative_prompt")
	require.NotContains(t, string(raw), "generate_audio")
	require.NotContains(t, string(raw), `"ratio"`)
}

func TestBuildMiniMaxEmptyImageRoleStaysReference(t *testing.T) {
	body, err := buildMiniMaxRequest(relaycommon.TaskSubmitReq{
		Prompt:     "奔跑",
		Resolution: "1080p",
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"image_url": map[string]interface{}{"url": "https://example.com/a.png"},
				},
			},
		},
	}, "hailuo-video-h3")
	require.NoError(t, err)
	require.Equal(t, "MiniMax-H3", body.Model)
	require.Equal(t, "768P", body.Resolution)
	require.Equal(t, 6, body.Duration)

	fourK, err := buildMiniMaxRequest(relaycommon.TaskSubmitReq{
		Prompt:     "奔跑",
		Resolution: "4K",
	}, "hailuo-video-h3")
	require.NoError(t, err)
	require.Equal(t, "2K", fourK.Resolution)
	require.Equal(t, "reference_image", body.Content[1].Role)
}

func TestBuildMiniMaxReferenceVideo(t *testing.T) {
	body, err := buildMiniMaxRequest(relaycommon.TaskSubmitReq{
		Prompt:     "参考视频中的动作节奏",
		Resolution: "768P",
		Ratio:      "9:16",
		Duration:   8,
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "video_url",
					"video_url": map[string]interface{}{"url": "https://example.com/reference.mp4"},
				},
			},
		},
	}, "hailuo-video-h3")
	require.NoError(t, err)
	require.Equal(t, "9:16", body.Ratio)
	require.Equal(t, "reference_video", body.Content[1].Role)
	require.Equal(t, "https://example.com/reference.mp4", body.Content[1].VideoURL.URL)
}

func TestBuildMiniMaxRejectsMixedFrameAndReference(t *testing.T) {
	_, err := buildMiniMaxRequest(relaycommon.TaskSubmitReq{
		Prompt: "混合",
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"role":      "first_frame",
					"image_url": map[string]interface{}{"url": "https://example.com/a.png"},
				},
				map[string]interface{}{
					"type":      "video_url",
					"role":      "reference_video",
					"video_url": map[string]interface{}{"url": "https://example.com/a.mp4"},
				},
			},
		},
	}, "hailuo-video-h3")
	require.Error(t, err)
	require.Contains(t, err.Error(), "参考素材")
}

func TestBuildMiniMaxRejectsResolutionDurationAndAsset(t *testing.T) {
	_, err := buildMiniMaxRequest(relaycommon.TaskSubmitReq{
		Prompt:     "清晰",
		Resolution: "720P",
	}, "hailuo-video-h3")
	require.Error(t, err)
	require.Contains(t, err.Error(), "768P")

	_, err = buildMiniMaxRequest(relaycommon.TaskSubmitReq{
		Prompt:   "太短",
		Duration: 3,
	}, "hailuo-video-h3")
	require.Error(t, err)
	require.Contains(t, err.Error(), "4 到 15")

	_, err = buildMiniMaxRequest(relaycommon.TaskSubmitReq{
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
	}, "hailuo-video-h3")
	require.Error(t, err)
	require.Contains(t, err.Error(), "asset://")
}

func TestFetchMiniMaxTaskUsesGenerationPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	service.InitHttpClient()

	a := &TaskAdaptor{}
	resp, err := a.FetchTask(server.URL, "secret", map[string]any{
		"task_id": "cgt-1",
		"req_key": "hailuo-video-h3",
	}, "")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, "/video/generation/tasks/cgt-1", gotPath)
}

func TestParseMiniMaxQuerySuccess(t *testing.T) {
	a := &TaskAdaptor{}
	info, err := a.ParseTaskResult([]byte(`{
		"task": {
			"id": "cgt-1",
			"model": "MiniMax-H3",
			"status": "succeeded",
			"content": {"url": "https://example.com/result.mp4"},
			"usage": {"total_seconds": 5, "output_seconds": 5}
		}
	}`))
	require.NoError(t, err)
	require.Equal(t, string(model.TaskStatusSuccess), info.Status)
	require.Equal(t, "https://example.com/result.mp4", info.Url)
	require.Equal(t, 0, info.TotalTokens)
}

func TestMiniMaxDoResponseReadsTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/video/generations", nil)
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"task_id":"cgt-9"}`)),
	}
	a := &TaskAdaptor{minimaxModel: "MiniMax-H3"}
	info := &relaycommon.RelayInfo{TaskRelayInfo: &relaycommon.TaskRelayInfo{PublicTaskID: "task_pub"}}
	taskID, _, taskErr := a.DoResponse(c, resp, info)
	require.Nil(t, taskErr)
	require.Equal(t, "cgt-9", taskID)
}

func TestMiniMaxRequestURL(t *testing.T) {
	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com/",
	}, OriginModelName: "hailuo-video-h3", TaskRelayInfo: &relaycommon.TaskRelayInfo{}})
	got, err := a.BuildRequestURL(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com/",
	}, OriginModelName: "hailuo-video-h3"})
	require.NoError(t, err)
	require.Equal(t, "https://api-aigc.fzyinghe.com/video/generation/tasks", got)
}
