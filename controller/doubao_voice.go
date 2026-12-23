package controller

import (
	"encoding/json"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/doubaovoice"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
)

type voiceCloneRequest struct {
	Model           string          `json:"model"`
	SpeakerID       string          `json:"speaker_id"`
	CustomSpeakerID string          `json:"custom_speaker_id"`
	Audio           json.RawMessage `json:"audio"`
	Language        *int            `json:"language"`
	ExtraParams     json.RawMessage `json:"extra_params"`
}

func DoubaoVoiceList(c *gin.Context) {
	voiceID := strings.TrimSpace(c.Query("id"))
	if voiceID == "" {
		voiceID = strings.TrimSpace(c.Query("voice_id"))
	}
	if voiceID == "" {
		voiceID = strings.TrimSpace(c.Param("id"))
	}
	if strings.EqualFold(voiceID, "clone") {
		common.ApiErrorMsg(c, "请使用 POST /v1/audio/voices/clone 注册音色")
		return
	}
	if voiceID == "" {
		if !tokenAllowsDoubaoVoice(c, doubaovoice.ModelTTS30) {
			return
		}
		common.ApiSuccess(c, gin.H{
			"object": "list",
			"model":  doubaovoice.ModelTTS30,
			"voices": doubaovoice.SystemVoices,
		})
		return
	}
	queryCreatedVoice(c, voiceID, strings.TrimSpace(c.Query("custom_speaker_id")), strings.TrimSpace(c.Query("model")))
}

func DoubaoVoiceClone(c *gin.Context) {
	var req voiceCloneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorMsg(c, "请求体解析失败")
		return
	}
	if strings.TrimSpace(req.SpeakerID) == "" {
		common.ApiErrorMsg(c, "speaker_id 不能为空")
		return
	}
	if len(req.Audio) == 0 || string(req.Audio) == "null" {
		common.ApiErrorMsg(c, "audio 不能为空")
		return
	}
	channel, apiKey, ok := pickDoubaoVoiceChannel(c, req.Model)
	if !ok {
		return
	}
	payload := map[string]any{
		"speaker_id": req.SpeakerID,
		"audio":      json.RawMessage(req.Audio),
	}
	if req.CustomSpeakerID != "" {
		payload["custom_speaker_id"] = req.CustomSpeakerID
	}
	if req.Language != nil {
		payload["language"] = *req.Language
	}
	if len(req.ExtraParams) > 0 && string(req.ExtraParams) != "null" {
		payload["extra_params"] = json.RawMessage(req.ExtraParams)
	}
	status, body, err := doubaovoice.CloneVoice(channel.GetBaseURL(), apiKey, channel.GetSetting().Proxy, payload)
	writeUpstreamJSON(c, status, body, err)
}

func queryCreatedVoice(c *gin.Context, speakerID, customSpeakerID, modelName string) {
	channel, apiKey, ok := pickDoubaoVoiceChannel(c, modelName)
	if !ok {
		return
	}
	payload := map[string]any{"speaker_id": speakerID}
	if customSpeakerID != "" {
		payload["custom_speaker_id"] = customSpeakerID
	}
	status, body, err := doubaovoice.QueryVoice(channel.GetBaseURL(), apiKey, channel.GetSetting().Proxy, payload)
	writeUpstreamJSON(c, status, body, err)
}

func pickDoubaoVoiceChannel(c *gin.Context, modelName string) (channel *model.Channel, apiKey string, ok bool) {
	if strings.TrimSpace(modelName) == "" {
		modelName = doubaovoice.ModelTTS30
	}
	if !tokenAllowsDoubaoVoice(c, modelName) {
		return nil, "", false
	}
	group := common.GetContextKeyString(c, constant.ContextKeyTokenGroup)
	if group == "" {
		group = common.GetContextKeyString(c, constant.ContextKeyUsingGroup)
	}
	retry := 0
	selected, _, err := service.CacheGetRandomSatisfiedChannel(&service.RetryParam{
		Ctx:        c,
		TokenGroup: group,
		ModelName:  modelName,
		Retry:      &retry,
	})
	if err != nil || selected == nil {
		common.ApiErrorMsg(c, "没有可用的豆包语音渠道")
		return nil, "", false
	}
	if selected.Type != constant.ChannelTypeDoubaoVoice {
		common.ApiErrorMsg(c, "当前模型未配置到豆包语音渠道")
		return nil, "", false
	}
	key, _, keyErr := selected.GetNextEnabledKey()
	if keyErr != nil || strings.TrimSpace(key) == "" {
		common.ApiErrorMsg(c, "豆包语音渠道密钥不可用")
		return nil, "", false
	}
	return selected, key, true
}

func tokenAllowsDoubaoVoice(c *gin.Context, modelName string) bool {
	if !common.GetContextKeyBool(c, constant.ContextKeyTokenModelLimitEnabled) {
		return true
	}
	raw, ok := common.GetContextKey(c, constant.ContextKeyTokenModelLimit)
	if !ok {
		common.ApiErrorMsg(c, "当前令牌无权使用该模型")
		return false
	}
	tokenModelLimit, ok := raw.(map[string]bool)
	if !ok {
		common.ApiErrorMsg(c, "当前令牌无权使用该模型")
		return false
	}
	matchName := ratio_setting.FormatMatchingModelName(modelName)
	if _, allowed := tokenModelLimit[matchName]; !allowed {
		common.ApiErrorMsg(c, "当前令牌无权使用该模型")
		return false
	}
	return true
}

func writeUpstreamJSON(c *gin.Context, status int, body []byte, err error) {
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	var parsed any = gin.H{}
	if len(body) > 0 {
		if unmarshalErr := json.Unmarshal(body, &parsed); unmarshalErr != nil {
			parsed = string(body)
		}
	}
	if status < 200 || status >= 300 {
		message := "上游请求失败"
		if obj, ok := parsed.(map[string]any); ok {
			if msg, ok := obj["message"].(string); ok && strings.TrimSpace(msg) != "" {
				message = msg
			}
		}
		c.JSON(status, gin.H{
			"success": false,
			"message": message,
			"data":    parsed,
		})
		return
	}
	common.ApiSuccess(c, parsed)
}
