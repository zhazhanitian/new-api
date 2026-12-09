package huanchang

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/relay/channel"
	"github.com/QuantumNous/new-api/relay/channel/task/doubao"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

// 欢畅 V3 与火山创建视频任务的报文一致，路径是 /v3/video/tasks。
// 状态词 queued / running / succeeded 火山适配器已经识别。
const taskPath = "/v3/video/tasks"

// ModelList 是欢畅上游的模型 ID，没有火山的时间尾缀。
var ModelList = []string{
	"doubao-seedance-2.0",
	"doubao-seedance-2.0-fast",
	"doubao-seedance-2.0-mini",
	"doubao-seedance-2.5",
	"doubao-seedance-2.5-flash",
}

type TaskAdaptor struct {
	doubao.TaskAdaptor
	baseURL string
}

func (a *TaskAdaptor) Init(info *relaycommon.RelayInfo) {
	a.TaskAdaptor.Init(info)
	if info != nil {
		a.baseURL = strings.TrimRight(info.ChannelBaseUrl, "/")
	}
}

func (a *TaskAdaptor) BuildRequestURL(_ *relaycommon.RelayInfo) (string, error) {
	return a.baseURL + taskPath, nil
}

// DoRequest 必须由外层实现。嵌入的火山 DoRequest 会把接收者收成火山适配器，
// 随后 BuildRequestURL 仍会拼出 /api/v3。
func (a *TaskAdaptor) DoRequest(c *gin.Context, info *relaycommon.RelayInfo, requestBody io.Reader) (*http.Response, error) {
	return channel.DoTaskApiRequest(a, c, info, requestBody)
}

func (a *TaskAdaptor) FetchTask(baseUrl, key string, body map[string]any, proxy string) (*http.Response, error) {
	taskID, ok := body["task_id"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid task_id")
	}

	uri := fmt.Sprintf("%s%s/%s", strings.TrimRight(baseUrl, "/"), taskPath, taskID)
	req, err := http.NewRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	client, err := service.GetHttpClientWithProxy(proxy)
	if err != nil {
		return nil, fmt.Errorf("new proxy http client failed: %w", err)
	}
	return client.Do(req)
}

func (a *TaskAdaptor) GetModelList() []string {
	return ModelList
}

func (a *TaskAdaptor) GetChannelName() string {
	return "huanchang-video"
}
