package huanchang

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

func TestBuildRequestURL(t *testing.T) {
	a := &TaskAdaptor{}
	a.Init(&relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: "https://api-aigc.fzyinghe.com/",
	}})
	got, err := a.BuildRequestURL(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://api-aigc.fzyinghe.com/v3/video/tasks" {
		t.Fatalf("url = %s", got)
	}
}

func TestDoRequestPostsV3Path(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cgt-1"}`))
	}))
	defer server.Close()
	service.InitHttpClient()

	info := &relaycommon.RelayInfo{ChannelMeta: &relaycommon.ChannelMeta{
		ChannelBaseUrl: server.URL,
		ApiKey:         "secret",
	}}
	a := &TaskAdaptor{}
	a.Init(info)

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/video/generations", nil)

	resp, err := a.DoRequest(c, info, strings.NewReader(`{"model":"doubao-seedance-2.0"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if gotPath != "/v3/video/tasks" {
		t.Fatalf("path = %s", gotPath)
	}
}

func TestFetchTaskUsesV3Path(t *testing.T) {
	var gotPath, gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"task_1","status":"running"}`))
	}))
	defer server.Close()
	service.InitHttpClient()

	a := &TaskAdaptor{}
	resp, err := a.FetchTask(server.URL+"/", "secret", map[string]any{"task_id": "task_1"}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if gotPath != "/v3/video/tasks/task_1" {
		t.Fatalf("path = %s", gotPath)
	}
	if gotAuth != "Bearer secret" {
		t.Fatalf("auth = %s", gotAuth)
	}
}

func TestParseTaskResultAcceptsRunning(t *testing.T) {
	a := &TaskAdaptor{}
	info, err := a.ParseTaskResult([]byte(`{"id":"task_1","status":"running","model":"doubao-seedance-2.0"}`))
	if err != nil {
		t.Fatal(err)
	}
	if info.Status == "" {
		t.Fatal("empty status")
	}
}
