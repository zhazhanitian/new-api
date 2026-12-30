package tokenhub

import (
	"fmt"
	"path"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

type queryError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

func parseTaskResult(respBody []byte) (*relaycommon.TaskInfo, error) {
	var raw map[string]any
	if err := common.Unmarshal(respBody, &raw); err != nil {
		return nil, err
	}
	info := &relaycommon.TaskInfo{}
	status, _ := raw["status"].(string)
	switch strings.ToLower(status) {
	case "queued", "pending":
		info.Status = model.TaskStatusQueued
		info.Progress = "10%"
	case "in_progress", "processing", "running":
		info.Status = model.TaskStatusInProgress
		info.Progress = "50%"
	case "completed", "succeeded", "success":
		info.Status = model.TaskStatusSuccess
		info.Progress = "100%"
		files := extractFiles(raw)
		if len(files) > 0 {
			info.Url = files[0].URL
		}
	case "failed", "error":
		info.Status = model.TaskStatusFailure
		info.Progress = "100%"
		info.Reason = extractErrorMessage(raw)
	default:
		if msg := extractErrorMessage(raw); msg != "" && status == "" {
			info.Status = model.TaskStatusFailure
			info.Progress = "100%"
			info.Reason = msg
			return info, nil
		}
		info.Status = model.TaskStatusInProgress
		info.Progress = "30%"
	}
	return info, nil
}

func extractErrorMessage(raw map[string]any) string {
	if errObj, ok := raw["error"].(map[string]any); ok {
		if msg, _ := errObj["message"].(string); msg != "" {
			return msg
		}
		if code, _ := errObj["code"].(string); code != "" {
			return code
		}
	}
	if msg, _ := raw["message"].(string); msg != "" {
		return msg
	}
	return "task failed"
}

func extractFiles(raw map[string]any) []dto.Task3DFile {
	files := make([]dto.Task3DFile, 0)
	if data, ok := raw["data"].([]any); ok {
		for _, item := range data {
			obj, ok := item.(map[string]any)
			if !ok {
				continue
			}
			preview, _ := obj["preview_image_url"].(string)
			if preview == "" {
				preview, _ = obj["image_url"].(string)
			}
			if url, _ := obj["url"].(string); url != "" {
				format, _ := obj["type"].(string)
				if format == "" {
					if name, _ := obj["name"].(string); name != "" {
						format = strings.TrimPrefix(strings.ToLower(path.Ext(name)), ".")
					}
				}
				files = append(files, dto.Task3DFile{URL: url, Format: strings.ToLower(format), PreviewURL: preview})
			}
			for _, key := range []string{"glb_url", "obj_url", "fbx_url"} {
				if url, _ := obj[key].(string); url != "" {
					files = append(files, dto.Task3DFile{
						URL:        url,
						Format:     strings.TrimSuffix(key, "_url"),
						PreviewURL: preview,
					})
				}
			}
		}
	}
	if data, ok := raw["data"].(map[string]any); ok {
		url, _ := data["url"].(string)
		cover, _ := data["cover_url"].(string)
		if url != "" {
			files = append(files, dto.Task3DFile{URL: url, PreviewURL: cover, Format: formatFromURL(url)})
		}
	}
	if output, ok := raw["output"].(map[string]any); ok {
		url, _ := output["model_url"].(string)
		preview, _ := output["rendered_image_url"].(string)
		if preview == "" {
			preview, _ = output["generated_image_url"].(string)
		}
		if url != "" {
			files = append(files, dto.Task3DFile{URL: url, PreviewURL: preview, Format: formatFromURL(url)})
		}
	}
	return files
}

func formatFromURL(rawURL string) string {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(strings.Split(rawURL, "?")[0]), "."))
	return ext
}

func convertToOpenAI3DTask(originTask *model.Task) ([]byte, error) {
	var raw map[string]any
	if len(originTask.Data) > 0 {
		_ = common.Unmarshal(originTask.Data, &raw)
	}
	if raw == nil {
		raw = map[string]any{}
	}

	usd := float64(originTask.Quota) / common.QuotaPerUnit
	cny := usd * operation_setting.USDExchangeRate
	result := &dto.OpenAI3DTask{
		TaskID:     originTask.TaskID,
		Object:     "3d.generation",
		Model:      originTask.Properties.OriginModelName,
		Status:     string(originTask.Status),
		Progress:   originTask.Progress,
		FailReason: originTask.FailReason,
		Amount:     fmt.Sprintf("%.6f", cny),
		SubmitTime: originTask.SubmitTime,
		Files:      extractFiles(raw),
	}
	if originTask.FinishTime > 0 {
		result.FinishTime = originTask.FinishTime
	}
	if created, ok := raw["created_at"].(float64); ok {
		result.CreatedAt = int64(created)
	}

	credits := extractConsumedCredits(originTask.Data)
	if credits <= 0 {
		if bc := originTask.PrivateData.BillingContext; bc != nil {
			credits = bc.EstimatedCredits
		}
	}
	if isCreditModel(originTask.Properties.OriginModelName) || credits > 0 {
		result.Usage = &dto.Task3DUsage{Credits: credits}
	}
	return common.Marshal(result)
}
