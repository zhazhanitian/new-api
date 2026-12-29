package huanchang

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/relay/channel"
	hcimage "github.com/QuantumNous/new-api/relay/channel/huanchang"
	"github.com/QuantumNous/new-api/relay/channel/task/doubao"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

// 欢畅 V3 与火山创建视频任务的报文一致，路径是 /v3/video/tasks。
// 状态词 queued / running / succeeded 火山适配器已经识别。
const taskPath = "/v3/video/tasks"

// ModelList 是调用方和后台模型列表使用的 ID，不带 -hc。
// 渠道里把原名映射成同名加 -hc，任务记录保留这个内部名；发给欢畅之前再去掉。
var ModelList = []string{
	"doubao-seedance-2.0",
	"doubao-seedance-2.0-fast",
	"doubao-seedance-2.0-mini",
	"doubao-seedance-2.5",
	"doubao-seedance-2.5-flash",
	"wan3.0-video",
	"wan3.0-video-prime",
	"happywan",
	"happywan-prime",
	"hailuo-video-h3",
	"kling-video-3.0",
	"kling-video-3.0-omni",
	"kling-video-3.0-turbo",
	"doubao-seedream-5.5",
	"doubao-seedream-5.0-pro",
	"doubao-seedream-5.0-flash",
}

type TaskAdaptor struct {
	doubao.TaskAdaptor
	baseURL       string
	wanModel      string
	minimaxModel  string
	klingModel    string
	klingImage    bool
	gptImageModel string
}

func (a *TaskAdaptor) Init(info *relaycommon.RelayInfo) {
	a.TaskAdaptor.Init(info)
	if info != nil {
		a.baseURL = strings.TrimRight(info.ChannelBaseUrl, "/")
	}
}

func (a *TaskAdaptor) ValidateRequestAndSetAction(c *gin.Context, info *relaycommon.RelayInfo) *dto.TaskError {
	if c.GetInt("relay_mode") == relayconstant.RelayMode3DTaskSubmit {
		return a.TaskAdaptor.ValidateRequestAndSetAction(c, info)
	}
	var req relaycommon.TaskSubmitReq
	if err := common.UnmarshalBodyReusable(c, &req); err != nil {
		return service.TaskErrorWrapperLocal(err, "invalid_request", http.StatusBadRequest)
	}
	originalModel := c.GetString("original_model")
	if _, ok := a.seedreamUpstreamModel(info, seedreamCandidates(info, req.Model, originalModel)...); ok {
		return a.validateSeedreamTask(c, info, req)
	}
	if gptImageUpstreamID(req.Model) != "" || gptImageUpstreamID(originalModel) != "" || gptImageIDFromInfo(info) != "" {
		return a.validateGptImage(c, info, req)
	}
	if !isDashScopeVideo(req.Model) && !isDashScopeVideo(originalModel) && wanUpstreamModel(info) == "" &&
		!isMiniMaxH3(req.Model) && !isMiniMaxH3(originalModel) && miniMaxUpstreamModel(info) == "" &&
		!isKlingV3(req.Model) && !isKlingV3(originalModel) && klingUpstreamModel(info) == "" {
		return a.TaskAdaptor.ValidateRequestAndSetAction(c, info)
	}
	if strings.TrimSpace(req.Model) == "" {
		req.Model = originalModel
	}
	if isKlingV3(req.Model) || isKlingV3(originalModel) || klingUpstreamModel(info) != "" {
		return a.validateKling(c, info, req)
	}
	if isMiniMaxH3(req.Model) || isMiniMaxH3(originalModel) || miniMaxUpstreamModel(info) != "" {
		return a.validateMiniMax(c, info, req)
	}
	if isHappyWan(req.Model) || isHappyWan(originalModel) || isHappyWan(wanUpstreamModel(info)) {
		return a.validateHappyWan(c, info, req)
	}
	return a.validateWan(c, info, req)
}

func (a *TaskAdaptor) BuildRequestURL(info *relaycommon.RelayInfo) (string, error) {
	if _, ok := a.seedreamUpstreamModel(info); ok {
		baseURL := a.baseURL
		if info != nil && info.ChannelBaseUrl != "" {
			baseURL = info.ChannelBaseUrl
		}
		return hcimage.SeedreamRequestURL(baseURL), nil
	}
	if a.gptImageModel != "" || gptImageIDFromInfo(info) != "" {
		return a.baseURL + gptImageTaskPath, nil
	}
	if a.klingModel != "" {
		return a.baseURL + klingSubmitPath(a.klingModel, a.klingImage), nil
	}
	if a.wanModel != "" || a.minimaxModel != "" || dashScopeUpstreamModel(info) != "" || miniMaxUpstreamModel(info) != "" {
		return a.baseURL + wanTaskPath, nil
	}
	return a.baseURL + taskPath, nil
}

func (a *TaskAdaptor) BuildRequestBody(c *gin.Context, info *relaycommon.RelayInfo) (io.Reader, error) {
	req, err := relaycommon.GetTaskRequest(c)
	if err != nil {
		return nil, err
	}
	if gptImageUpstreamID(req.Model) != "" || gptImageIDFromInfo(info) != "" {
		return a.buildGptImageBody(c, info, req)
	}
	if isKlingV3(req.Model) || klingUpstreamModel(info) != "" {
		return a.buildKlingBody(c, info, req)
	}
	if isMiniMaxH3(req.Model) || miniMaxUpstreamModel(info) != "" {
		return a.buildMiniMaxBody(c, info, req)
	}
	modelName := dashScopeModelOf(info, req)
	if isHappyWan(modelName) {
		return a.buildHappyWanBody(c, info, req)
	}
	if isWan30(modelName) {
		return a.buildWanBody(c, info, req)
	}
	return a.buildSeedanceBody(c, info, req)
}

// buildSeedanceBody 在火山报文发出前去掉 -hc。任务上的 UpstreamModelName 保持映射后的内部名。
func (a *TaskAdaptor) buildSeedanceBody(c *gin.Context, info *relaycommon.RelayInfo, req relaycommon.TaskSubmitReq) (io.Reader, error) {
	marked := seedanceModelWithoutHC(info, req.Model)
	if info == nil || marked == "" {
		return a.TaskAdaptor.BuildRequestBody(c, info)
	}
	savedUpstream := info.UpstreamModelName
	savedMapped := info.IsModelMapped
	info.UpstreamModelName = marked
	info.IsModelMapped = true
	defer func() {
		info.UpstreamModelName = savedUpstream
		info.IsModelMapped = savedMapped
	}()
	return a.TaskAdaptor.BuildRequestBody(c, info)
}

func (a *TaskAdaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (string, []byte, *dto.TaskError) {
	if a.gptImageModel != "" {
		return a.doGptImageResponse(c, resp, info)
	}
	if a.klingModel != "" {
		return a.doKlingResponse(c, resp, info)
	}
	if a.minimaxModel != "" {
		return a.doMiniMaxResponse(c, resp, info)
	}
	if a.wanModel != "" {
		return a.doWanResponse(c, resp, info)
	}
	return a.TaskAdaptor.DoResponse(c, resp, info)
}

func (a *TaskAdaptor) EstimateBilling(c *gin.Context, info *relaycommon.RelayInfo) map[string]float64 {
	if _, ok := a.seedreamUpstreamModel(info); ok {
		return nil
	}
	if gptImageIDFromInfo(info) != "" {
		return nil
	}
	if dashScopeUpstreamModel(info) != "" || miniMaxUpstreamModel(info) != "" || klingUpstreamModel(info) != "" {
		return nil
	}
	return a.TaskAdaptor.EstimateBilling(c, info)
}

func (a *TaskAdaptor) ParseTaskResult(body []byte) (*relaycommon.TaskInfo, error) {
	if info, ok, err := parseGptImageQuery(body); ok {
		return info, err
	}
	if info, ok, err := parseWanQuery(body); ok {
		return info, err
	}
	if info, ok, err := parseKlingQuery(body); ok {
		return info, err
	}
	if info, ok, err := parseMiniMaxQuery(body); ok {
		return info, err
	}
	return a.TaskAdaptor.ParseTaskResult(body)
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

	// 本地后台 goroutine 执行的 Seedream 任务没有上游 task ID，GetUpstreamTaskID 会回退成 task_ 公开号。
	// 这里直接返回错误，阻止 15 秒轮询器拿公开号去请求上游或改写本地任务状态。
	if strings.HasPrefix(taskID, "task_") {
		if _, isSeedream := hcimage.SeedreamModelFromBase(baseUrl, stringField(body, "model"), stringField(body, "req_key")); isSeedream {
			return nil, fmt.Errorf("huanchang seedream task %s is a local background task", taskID)
		}
	}

	path := taskPath
	upstream := strings.TrimSpace(stringField(body, "req_key"))
	modelName := stringField(body, "model")
	switch {
	case gptImageUpstreamID(upstream) != "" || (upstream == "" && gptImageUpstreamID(modelName) != ""):
		path = gptImageTaskPath
	case isKlingV3(upstream) || (upstream == "" && isKlingV3(modelName)):
		path = klingQueryPath
	case isDashScopeVideo(upstream) || isMiniMaxH3(upstream) || (upstream == "" && (isDashScopeVideo(modelName) || isMiniMaxH3(modelName))):
		path = wanTaskPath
	}
	uri := fmt.Sprintf("%s%s/%s", strings.TrimRight(baseUrl, "/"), path, taskID)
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

func stringField(body map[string]any, key string) string {
	value, _ := body[key].(string)
	return strings.TrimSpace(value)
}

func (a *TaskAdaptor) GetModelList() []string {
	return ModelList
}

func (a *TaskAdaptor) GetChannelName() string {
	return "huanchang-video"
}
