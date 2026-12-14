package huanchang

import (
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

func TestBuildKlingUsesPublicNameAndTextPath(t *testing.T) {
	body, err := buildKlingRequest(relaycommon.TaskSubmitReq{
		Prompt:     "宇航员站起身走了",
		Resolution: "1080P",
		Ratio:      "16:9",
		Duration:   5,
		Metadata: map[string]interface{}{
			"generate_audio": false,
			"prompt_extend":  true,
		},
	}, "kling-video-v3")
	require.NoError(t, err)
	require.Equal(t, "kling-video-v3", body.Model)
	require.Equal(t, "1080p", body.Settings.Resolution)
	require.Equal(t, "16:9", body.Settings.AspectRatio)
	require.Equal(t, 5, *body.Settings.Duration)
	require.Equal(t, "off", body.Settings.Audio)
	require.Empty(t, body.Contents)

	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com",
	}})
	a.klingModel = body.Model
	got, err := a.BuildRequestURL(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com",
	}})
	require.NoError(t, err)
	require.Equal(t, "https://api-aigc.fzyinghe.com/kling/v3/text-to-video", got)
}

func TestBuildKlingFirstFrameDropsRatioAndUsesImagePath(t *testing.T) {
	body, err := buildKlingRequest(relaycommon.TaskSubmitReq{
		Model:      "kling-video-3.0",
		Prompt:     "人物向前走",
		Resolution: "720p",
		Ratio:      "9:16",
		Metadata: map[string]interface{}{
			"generate_audio": true,
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"role":      "first_frame",
					"image_url": map[string]interface{}{"url": "https://example.com/a.png"},
				},
			},
		},
	}, "kling-video-v3")
	require.NoError(t, err)
	require.Equal(t, "native", body.Settings.Audio)
	require.Empty(t, body.Settings.AspectRatio)
	require.Equal(t, "first_frame", body.Contents[0].Type)
	require.Equal(t, 5, *body.Settings.Duration)

	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com/",
	}})
	a.klingModel = "kling-video-v3"
	a.klingImage = true
	got, err := a.BuildRequestURL(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com/",
	}})
	require.NoError(t, err)
	require.Equal(t, "https://api-aigc.fzyinghe.com/kling/v3/image-to-video", got)
}

func TestKlingSubmitPathByModel(t *testing.T) {
	base := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com",
	}}
	cases := []struct {
		model string
		image bool
		path  string
	}{
		{"kling-video-v3", false, "/kling/v3/text-to-video"},
		{"kling-video-v3", true, "/kling/v3/image-to-video"},
		{"kling-video-v3-turbo", false, "/kling/turbo/text-to-video"},
		{"kling-video-v3-turbo", true, "/kling/turbo/image-to-video"},
		{"kling-video-v3-omni", false, "/kling/omni"},
		{"kling-video-v3-omni", true, "/kling/omni"},
	}
	for _, item := range cases {
		a := &TaskAdaptor{}
		a.Init(base)
		a.klingModel = item.model
		a.klingImage = item.image
		got, err := a.BuildRequestURL(base)
		require.NoError(t, err)
		require.Equal(t, "https://api-aigc.fzyinghe.com"+item.path, got)
	}
}

func TestBuildKlingOmniReferenceVideo(t *testing.T) {
	body, err := buildKlingRequest(relaycommon.TaskSubmitReq{
		Prompt: "按参考视频的动作",
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":           "video_url",
					"role":           "reference_video",
					"reference_type": "base",
					"video_url":      map[string]interface{}{"url": "https://example.com/in.mp4"},
				},
			},
		},
	}, "kling-video-v3-omni")
	require.NoError(t, err)
	require.Equal(t, "kling-video-v3-omni", body.Model)
	require.Equal(t, "base_video", body.Contents[0].Type)
	require.Equal(t, "16:9", body.Settings.AspectRatio)
	require.Equal(t, "off", body.Settings.Audio)

	_, err = buildKlingRequest(relaycommon.TaskSubmitReq{
		Prompt: "有声参考",
		Metadata: map[string]interface{}{
			"generate_audio": true,
			"content": []interface{}{
				map[string]interface{}{
					"type":      "video_url",
					"role":      "reference_video",
					"video_url": map[string]interface{}{"url": "https://example.com/in.mp4"},
				},
			},
		},
	}, "kling-video-v3-omni")
	require.Error(t, err)
	require.Contains(t, err.Error(), "参考视频")
}

func TestBuildKlingTurboRejects4K(t *testing.T) {
	_, err := buildKlingRequest(relaycommon.TaskSubmitReq{
		Prompt:     "快跑",
		Resolution: "4K",
	}, "kling-video-v3-turbo")
	require.Error(t, err)
	require.Contains(t, err.Error(), "4K")
}

func TestFetchKlingTaskUsesKlingPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	service.InitHttpClient()

	a := &TaskAdaptor{}
	resp, err := a.FetchTask(server.URL, "secret", map[string]any{
		"task_id": "kid-1",
		"model":   "kling-video-3.0-omni",
	}, "")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, "/kling/tasks/kid-1", gotPath)
}

func TestParseKlingQuerySuccess(t *testing.T) {
	a := &TaskAdaptor{}
	info, err := a.ParseTaskResult([]byte(`{
		"code": 0,
		"data": [{
			"id": "kid-1",
			"status": "succeeded",
			"outputs": [{"type": "video", "url": "https://example.com/out.mp4"}]
		}]
	}`))
	require.NoError(t, err)
	require.Equal(t, string(model.TaskStatusSuccess), info.Status)
	require.Equal(t, "https://example.com/out.mp4", info.Url)
}

func TestKlingDoResponseReadsDataID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/video/generations", nil)
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"code":0,"data":{"id":"kid-9"}}`)),
	}
	a := &TaskAdaptor{klingModel: "kling-video-v3"}
	info := &relaycommon.RelayInfo{TaskRelayInfo: &relaycommon.TaskRelayInfo{PublicTaskID: "task_pub"}}
	taskID, _, taskErr := a.DoResponse(c, resp, info)
	require.Nil(t, taskErr)
	require.Equal(t, "kid-9", taskID)
}
