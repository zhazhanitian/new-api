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

func TestBuildWanTextRequest(t *testing.T) {
	body, err := buildWanRequest(relaycommon.TaskSubmitReq{
		Model:      "wan3.0-video-prime",
		Prompt:     "一只白猫在草地上走",
		Resolution: "720p",
		Ratio:      "16:9",
		Duration:   5,
		Metadata: map[string]interface{}{
			"generate_audio": true,
			"prompt_extend":  true,
			"watermark":      false,
		},
	}, "wan3.0-video-prime")
	require.NoError(t, err)
	require.Equal(t, "wan3.0-video-prime", body.Model)
	require.Equal(t, "一只白猫在草地上走", body.Input.Prompt)
	require.Empty(t, body.Input.Media)
	require.Equal(t, "720P", body.Parameters.Resolution)
	require.Equal(t, "16:9", body.Parameters.Ratio)
	require.Equal(t, 5, *body.Parameters.Duration)
	require.True(t, *body.Parameters.Audio)
	require.True(t, *body.Parameters.PromptExtend)
	require.False(t, *body.Parameters.Watermark)
}

func TestBuildWanAcceptsLegacyAudioAndPromptFields(t *testing.T) {
	body, err := buildWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "历史字段",
		Metadata: map[string]interface{}{
			"audio_generation": "Disabled",
			"enhance_prompt":   "Disabled",
		},
	}, "wan3.0-video")
	require.NoError(t, err)
	require.False(t, *body.Parameters.Audio)
	require.False(t, *body.Parameters.PromptExtend)

	preferred, err := buildWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "新字段优先",
		Metadata: map[string]interface{}{
			"generate_audio":   true,
			"audio_generation": "Disabled",
			"prompt_extend":    true,
			"enhance_prompt":   "Disabled",
		},
	}, "wan3.0-video")
	require.NoError(t, err)
	require.True(t, *preferred.Parameters.Audio)
	require.True(t, *preferred.Parameters.PromptExtend)

	_, err = buildWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "历史字段关闭改写",
		Metadata: map[string]interface{}{
			"enhance_prompt": "Disabled",
			"media": []interface{}{
				map[string]interface{}{"type": "file", "url": "https://example.com/brief.pdf"},
			},
		},
	}, "wan3.0-video")
	require.Error(t, err)
	require.Contains(t, err.Error(), "prompt_extend")
}

func TestBuildWanFirstFrameAndSmartDuration(t *testing.T) {
	body, err := buildWanRequest(relaycommon.TaskSubmitReq{
		Prompt:   "镜头缓慢推进",
		Duration: -1,
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"role":      "first_frame",
					"image_url": map[string]interface{}{"url": "https://example.com/first.png"},
				},
			},
		},
	}, "wan3.0-video")
	require.NoError(t, err)
	require.Equal(t, []wanMedia{{Type: "first_frame", URL: "https://example.com/first.png"}}, body.Input.Media)
	require.Equal(t, -1, *body.Parameters.Duration)
}

func TestBuildWanRejectsMixedFrameAndReference(t *testing.T) {
	_, err := buildWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "混合",
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"role":      "first_frame",
					"image_url": map[string]interface{}{"url": "https://example.com/first.png"},
				},
				map[string]interface{}{
					"type":      "image_url",
					"role":      "reference_image",
					"image_url": map[string]interface{}{"url": "https://example.com/ref.png"},
				},
			},
		},
	}, "wan3.0-video")
	require.Error(t, err)
	require.Contains(t, err.Error(), "首帧或尾帧")
}

func TestBuildWanFileForcesPromptExtend(t *testing.T) {
	body, err := buildWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "按文档生成",
		Metadata: map[string]interface{}{
			"media": []interface{}{
				map[string]interface{}{"type": "file", "url": "https://example.com/brief.pdf"},
			},
		},
	}, "wan3.0-video")
	require.NoError(t, err)
	require.Equal(t, "file", body.Input.Media[0].Type)
	require.True(t, *body.Parameters.PromptExtend)
}

func TestBuildWanRejectsAssetURL(t *testing.T) {
	_, err := buildWanRequest(relaycommon.TaskSubmitReq{
		Prompt: "人像",
		Metadata: map[string]interface{}{
			"content": []interface{}{
				map[string]interface{}{
					"type":      "image_url",
					"role":      "reference_image",
					"image_url": map[string]interface{}{"url": "asset://asset-20260724150000-abc12"},
				},
			},
		},
	}, "wan3.0-video")
	require.Error(t, err)
	require.Contains(t, err.Error(), "asset://")
}

func TestWanRequestURL(t *testing.T) {
	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com/",
	}, TaskRelayInfo: &relaycommon.TaskRelayInfo{}})
	a.wanModel = "wan3.0-video"
	got, err := a.BuildRequestURL(nil)
	require.NoError(t, err)
	require.Equal(t, "https://api-aigc.fzyinghe.com/video/generation/tasks", got)
}

func TestFetchWanTaskUsesGenerationPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":200,"data":{"status":"RUNNING","progress":40}}`))
	}))
	defer server.Close()
	service.InitHttpClient()

	a := &TaskAdaptor{}
	resp, err := a.FetchTask(server.URL, "secret", map[string]any{
		"task_id": "vg-1",
		"req_key": "wan3.0-video-prime",
	}, "")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, "/video/generation/tasks/vg-1", gotPath)
}

func TestParseWanQuerySuccess(t *testing.T) {
	a := &TaskAdaptor{}
	info, err := a.ParseTaskResult([]byte(`{
		"code": 200,
		"msg": "操作成功",
		"data": {
			"taskId": "vg-1",
			"status": "SUCCESS",
			"progress": 100,
			"resultUrl": "https://example.com/out.mp4",
			"failReason": null,
			"tokenUsage": {"outputTokens": 20000, "totalTokens": 20000}
		}
	}`))
	require.NoError(t, err)
	require.Equal(t, string(model.TaskStatusSuccess), info.Status)
	require.Equal(t, "https://example.com/out.mp4", info.Url)
	require.Equal(t, 20000, info.TotalTokens)
	require.Equal(t, "100%", info.Progress)
}

func TestWanDoResponseReadsOutputTaskID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/video/generations", nil)
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"output":{"task_id":"vg-9","task_status":"PENDING"}}`)),
	}
	a := &TaskAdaptor{wanModel: "wan3.0-video"}
	info := &relaycommon.RelayInfo{TaskRelayInfo: &relaycommon.TaskRelayInfo{PublicTaskID: "task_pub"}}
	taskID, _, taskErr := a.DoResponse(c, resp, info)
	require.Nil(t, taskErr)
	require.Equal(t, "vg-9", taskID)
}
