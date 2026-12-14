package huanchang

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestWithoutHCKeepsPublicNameAndStripsMark(t *testing.T) {
	require.Equal(t, "doubao-seedance-2.0", withoutHC("doubao-seedance-2.0"))
	require.Equal(t, "doubao-seedance-2.0", withoutHC("doubao-seedance-2.0-hc"))
	require.Equal(t, "kling-video-v3", withoutHC("kling-video-v3-hc"))
	require.Equal(t, "MiniMax-H3", withoutHC("MiniMax-H3-hc"))
	require.Equal(t, "other-model-hc", withoutHC("other-model-hc"))
}

func TestSeedanceMappedHCSendsPublicID(t *testing.T) {
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "doubao-seedance-2.0-hc",
			IsModelMapped:     true,
		},
		OriginModelName: "doubao-seedance-2.0",
	}

	body := readSeedanceBody(t, info, relaycommon.TaskSubmitReq{
		Model:  "doubao-seedance-2.0",
		Prompt: "一只猫",
	})
	require.Equal(t, "doubao-seedance-2.0", body["model"])
	require.Equal(t, "doubao-seedance-2.0-hc", info.UpstreamModelName)
	require.True(t, info.IsModelMapped)
}

func TestSeedanceDirectHCSendsPublicID(t *testing.T) {
	info := &relaycommon.RelayInfo{
		ChannelMeta:     &relaycommon.ChannelMeta{},
		OriginModelName: "doubao-seedance-2.0-fast-hc",
	}
	info.UpstreamModelName = "doubao-seedance-2.0-fast-hc"

	body := readSeedanceBody(t, info, relaycommon.TaskSubmitReq{
		Model:  "doubao-seedance-2.0-fast-hc",
		Prompt: "一只猫",
	})
	require.Equal(t, "doubao-seedance-2.0-fast", body["model"])
	require.Equal(t, "doubao-seedance-2.0-fast-hc", info.UpstreamModelName)
	require.False(t, info.IsModelMapped)
}

func TestWanAndKlingHCUseThirdPartyID(t *testing.T) {
	info := &relaycommon.RelayInfo{
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "wan3.0-video-hc",
			IsModelMapped:     true,
		},
		OriginModelName: "wan3.0-video",
	}
	require.Equal(t, "wan3.0-video", wanModelOf(info, relaycommon.TaskSubmitReq{Model: "wan3.0-video"}))

	info.OriginModelName = "happywan-prime"
	info.UpstreamModelName = "happywan-prime-hc"
	require.Equal(t, "happywan-prime", dashScopeModelOf(info, relaycommon.TaskSubmitReq{Model: "happywan-prime-hc"}))

	got, ok := klingUpstreamName("kling-video-3.0-omni-hc")
	require.True(t, ok)
	require.Equal(t, "kling-video-v3-omni", got)
	require.True(t, isMiniMaxH3("hailuo-video-h3-hc"))
}

func TestFetchTaskRoutesHCMark(t *testing.T) {
	cases := []struct {
		reqKey string
		path   string
	}{
		{reqKey: "doubao-seedance-2.0-hc", path: "/v3/video/tasks/task_1"},
		{reqKey: "wan3.0-video-prime-hc", path: "/video/generation/tasks/task_1"},
		{reqKey: "happywan-hc", path: "/video/generation/tasks/task_1"},
		{reqKey: "hailuo-video-h3-hc", path: "/video/generation/tasks/task_1"},
		{reqKey: "kling-video-3.0-turbo-hc", path: "/kling/tasks/task_1"},
	}
	for _, tc := range cases {
		t.Run(tc.reqKey, func(t *testing.T) {
			var gotPath string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"id":"task_1","status":"running"}`))
			}))
			defer server.Close()
			service.InitHttpClient()

			resp, err := (&TaskAdaptor{}).FetchTask(server.URL, "secret", map[string]any{
				"task_id": "task_1",
				"req_key": tc.reqKey,
			}, "")
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, tc.path, gotPath)
		})
	}
}

func readSeedanceBody(t *testing.T, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/video/generations", nil)
	c.Set("task_request", req)

	reader, err := (&TaskAdaptor{}).BuildRequestBody(c, info)
	require.NoError(t, err)
	raw, err := io.ReadAll(reader)
	require.NoError(t, err)
	var body map[string]any
	require.NoError(t, json.Unmarshal(raw, &body))
	return body
}
