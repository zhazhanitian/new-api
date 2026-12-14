package huanchang

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGptImagePixelSizeFitsRules(t *testing.T) {
	ratios := []string{"1:1", "3:2", "2:3", "4:3", "3:4", "5:4", "4:5", "16:9", "9:16", "2:1", "1:2", "21:9", "9:21", "3:1", "1:3"}
	for _, resolution := range []string{"1K", "2K", "4K"} {
		for _, ratio := range ratios {
			got, err := gptImagePixelSize(resolution, ratio)
			require.NoError(t, err, "%s %s", resolution, ratio)
			w, h := mustSize(t, got)
			require.Equal(t, 0, w%16)
			require.Equal(t, 0, h%16)
			require.LessOrEqual(t, w, gptImageMaxEdge)
			require.LessOrEqual(t, h, gptImageMaxEdge)
			pixels := w * h
			require.GreaterOrEqual(t, pixels, gptImageMinPixels)
			require.LessOrEqual(t, pixels, gptImageMaxPixels)
			long, short := w, h
			if h > w {
				long, short = h, w
			}
			require.LessOrEqual(t, float64(long)/float64(short), 3.000001)
		}
	}
	require.Equal(t, "1024x1024", mustPixel(t, "1K", "1:1"))
	require.Equal(t, "2048x2048", mustPixel(t, "2K", "1:1"))
	require.Equal(t, "2880x2880", mustPixel(t, "4K", "1:1"))
	require.Equal(t, "1280x720", mustPixel(t, "1K", "16:9"))
	require.Equal(t, "2048x1152", mustPixel(t, "2K", "16:9"))
	require.Equal(t, "3840x2160", mustPixel(t, "4K", "16:9"))
	require.Equal(t, "3840x1280", mustPixel(t, "4K", "3:1"))
	require.Equal(t, "1024x1024", mustPixel(t, "", ""))
	require.Equal(t, "2048x2048", mustPixel(t, "2K", ""))
	require.Equal(t, "1280x720", mustPixel(t, "", "16:9"))
}

func TestGptImageMappedHCSendsHuanchangBody(t *testing.T) {
	images := make([]string, 16)
	for i := range images {
		images[i] = "https://example.com/" + strconv.Itoa(i) + ".png"
	}
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gpt-image-2.6-flare-hc",
			IsModelMapped:     true,
		},
		OriginModelName: "OG-image-2.6-flare",
	}
	body := readGptImageBody(t, info, relaycommon.TaskSubmitReq{
		Model:      "OG-image-2.6-flare",
		Prompt:     "一只猫",
		Resolution: "2K",
		Ratio:      "16:9",
		N:          2,
		Images:     images,
		Metadata: map[string]interface{}{
			"background":  "transparent",
			"moderation":  "low",
			"mask_url":    "https://example.com/mask.png",
			"markup_url":  "https://example.com/markup.png",
			"complexity":  "high",
		},
		OutputFormat:      "png",
		OutputCompression: 80,
	})
	require.Equal(t, "gpt-image-2.6-flare", body["model"])
	require.Equal(t, "2048x1152", body["size"])
	require.Equal(t, "low", body["quality"])
	require.Equal(t, "low", body["moderation"])
	require.Equal(t, "https://example.com/mask.png", body["mask"])
	require.Equal(t, "https://example.com/markup.png", body["markup"])
	require.NotContains(t, body, "complexity")
	require.NotContains(t, body, "resolution")
	require.Len(t, body["image"].([]any), 15)
	require.Equal(t, "gpt-image-2.6-flare-hc", info.UpstreamModelName)
}

func TestGptImageExplicitSizePassesThrough(t *testing.T) {
	info := &relaycommon.RelayInfo{
		ChannelMeta:     &relaycommon.ChannelMeta{UpstreamModelName: "gpt-image-2.5-sunburst-hc"},
		OriginModelName: "gpt-image-2.5-sunburst",
	}
	body := readGptImageBody(t, info, relaycommon.TaskSubmitReq{
		Model:   "gpt-image-2.5-sunburst",
		Prompt:  "一只猫",
		Size:    "1536x1024",
		Quality: "high",
		Image:   "https://example.com/a.png",
	})
	require.Equal(t, "gpt-image-2.5-sunburst", body["model"])
	require.Equal(t, "1536x1024", body["size"])
	require.Equal(t, "high", body["quality"])
	require.Equal(t, "https://example.com/a.png", body["image"])
}

func TestFetchTaskUsesImagePathForHC(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":200,"data":{"taskId":"task_1","status":"queued"}}`))
	}))
	defer server.Close()
	service.InitHttpClient()
	resp, err := (&TaskAdaptor{}).FetchTask(server.URL, "secret", map[string]any{
		"task_id": "task_1",
		"req_key": "gpt-image-2.5-flare-hc",
	}, "")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, "/image/generation/tasks/task_1", gotPath)
}

func TestParseGptImageQuery(t *testing.T) {
	a := &TaskAdaptor{}
	queued, err := a.ParseTaskResult([]byte(`{"code":200,"msg":"操作成功","data":{"taskId":"task_1","status":"queued","createdAt":null}}`))
	require.NoError(t, err)
	require.Equal(t, model.TaskStatusQueued, queued.Status)

	done, err := a.ParseTaskResult([]byte(`{
		"code": 200,
		"data": {
			"taskId": "task_2",
			"status": "succeeded",
			"images": [{"url": "https://cdn/a.png"}, {"url": "https://cdn/b.png"}],
			"usage": {
				"input_tokens": 1782,
				"input_tokens_details": {"cached_tokens": 0, "image_tokens": 1508, "text_tokens": 274},
				"output_tokens": 1449,
				"output_tokens_details": {"image_tokens": 1449, "text_tokens": 0}
			}
		}
	}`))
	require.NoError(t, err)
	require.Equal(t, model.TaskStatusSuccess, done.Status)
	require.Equal(t, []string{"https://cdn/a.png", "https://cdn/b.png"}, done.Urls)
	require.Equal(t, 274, done.TokenUsage.TextInputTokens)
	require.Equal(t, 1508, done.TokenUsage.ImageInputTokens)
	require.Equal(t, 1449, done.TokenUsage.ImageOutputTokens)

	task := &model.Task{}
	task.PrivateData.BillingContext = &model.TaskBillingContext{
		OriginModelName: "OG-image-2.6-flare",
		GroupRatio:      1,
		QuotaPerUnit:    500000,
		BillingExpr:     `tier("actual", (p * 4 + cr * 1 + img * 6.4 + cc * 1.6 + img_o * 24) * 7 / 7.3)`,
	}
	require.Equal(t, 21826, a.AdjustBillingOnComplete(task, done))

	wan, err := a.ParseTaskResult([]byte(`{"code":200,"data":{"status":"RUNNING","progress":40}}`))
	require.NoError(t, err)
	require.Equal(t, model.TaskStatusInProgress, wan.Status)
}

func readGptImageBody(t *testing.T, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v2/image-tasks", nil)
	c.Set("task_request", req)
	reader, err := (&TaskAdaptor{}).BuildRequestBody(c, info)
	require.NoError(t, err)
	raw, err := io.ReadAll(reader)
	require.NoError(t, err)
	var body map[string]any
	require.NoError(t, json.Unmarshal(raw, &body))
	return body
}

func mustPixel(t *testing.T, resolution, ratio string) string {
	t.Helper()
	got, err := gptImagePixelSize(resolution, ratio)
	require.NoError(t, err)
	return got
}

func mustSize(t *testing.T, size string) (int, int) {
	t.Helper()
	parts := strings.Split(size, "x")
	require.Len(t, parts, 2)
	w, err := strconv.Atoi(parts[0])
	require.NoError(t, err)
	h, err := strconv.Atoi(parts[1])
	require.NoError(t, err)
	return w, h
}
