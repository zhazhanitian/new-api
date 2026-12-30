package tokenhub

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
)

const rodinBaseCNY = 2.72

func estimateCredits(modelName string, req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata) int {
	switch modelName {
	case ModelHy3D36:
		return estimateHy3D36Credits(req, meta, false)
	case ModelHy3D36Flash:
		return estimateHy3D36Credits(req, meta, true)
	case ModelHy3DExpress:
		credits := 15
		if meta.EnablePBR != nil && *meta.EnablePBR {
			credits += 10
		}
		return credits
	case ModelHy3DPolygenImage:
		return 50
	case ModelHy3DPolygenImage30:
		return 10
	case ModelHy3DPolygenFlashImg:
		return 8
	case ModelMioraT1:
		return 35
	case ModelMiora12:
		return 25
	case ModelTripo35:
		return estimateTripo35Credits(meta)
	case ModelTripo31:
		return estimateTripo31Credits(meta)
	case ModelTripoP1:
		return estimateTripoPCredits(meta, 30, 40)
	case ModelTripoP2:
		return estimateTripoPCredits(meta, 100, 100)
	case ModelHi3D30:
		return estimateHi3DCredits(modelName, meta)
	case ModelHi3D21:
		return estimateHi3DCredits(modelName, meta)
	default:
		return 1
	}
}

func estimateHy3D36Credits(req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata, flash bool) int {
	geometry := meta.GeometryOnly != nil && *meta.GeometryOnly
	text := strings.TrimSpace(meta.Prompt) != "" && len(meta.Images) == 0
	tex := strings.ToLower(metaString(req, "tex_res"))
	if flash {
		if geometry {
			if text {
				return 15
			}
			return 10
		}
		if text {
			return 30
		}
		return 25
	}
	if geometry {
		if text {
			return 30
		}
		return 25
	}
	if text {
		if tex == "8k" {
			return 65
		}
		return 50
	}
	if tex == "8k" {
		return 60
	}
	return 45
}

func textured(meta *dto.OpenAI3DMetadata) bool {
	return meta.GeometryOnly == nil || !*meta.GeometryOnly
}

func estimateTripo35Credits(meta *dto.OpenAI3DMetadata) int {
	credits := 30
	if textured(meta) {
		credits = 40
	}
	if strings.EqualFold(metaStringFromQuality(meta), "detailed") {
		credits += 15
	}
	return credits
}

func estimateTripo31Credits(meta *dto.OpenAI3DMetadata) int {
	text := strings.TrimSpace(meta.Prompt) != "" && len(meta.Images) == 0
	credits := 10
	if text {
		if textured(meta) {
			credits = 20
		}
	} else if textured(meta) {
		credits = 30
	} else {
		credits = 20
	}
	if strings.EqualFold(meta.PolygonType, "quadrilateral") || strings.EqualFold(meta.MeshMode, "quad") {
		credits += 5
	}
	return credits
}

func estimateTripoPCredits(meta *dto.OpenAI3DMetadata, textNoTex, imageNoTex int) int {
	text := strings.TrimSpace(meta.Prompt) != "" && len(meta.Images) == 0
	credits := imageNoTex
	if text {
		credits = textNoTex
	}
	if textured(meta) {
		credits += 10
	}
	return credits
}

func estimateHi3DCredits(modelName string, meta *dto.OpenAI3DMetadata) int {
	geometryOnly := meta.GeometryOnly != nil && *meta.GeometryOnly
	pbrOn := meta.EnablePBR == nil || *meta.EnablePBR
	res := strings.ToLower(meta.Resolution)
	credits := 0
	if modelName == ModelHi3D30 {
		if res == "2048master" {
			credits = 130
		} else {
			credits = 30
		}
	} else if res == "1536fast" {
		credits = 10
	} else {
		credits = 30
	}
	if !geometryOnly {
		credits += 10
		if pbrOn {
			credits += 5
		}
	}
	return credits
}

func estimateRodinCNY(req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata) float64 {
	tier := rodinTier(req, meta)
	textureMode := strings.ToLower(metaString(req, "texture_mode"))
	highTier := strings.Contains(tier, "High")
	if textureMode == "extreme-high" {
		if highTier {
			return 16.32
		}
		return 13.60
	}
	if highTier {
		return 5.44
	}
	return 2.72
}

func metaString(req dto.OpenAI3DRequest, key string) string {
	if req.Metadata == nil {
		return ""
	}
	v, _ := req.Metadata[key].(string)
	return v
}

func metaStringFromQuality(meta *dto.OpenAI3DMetadata) string {
	return meta.QualityLevel
}

func extractConsumedCredits(raw []byte) float64 {
	var payload map[string]any
	if err := common.Unmarshal(raw, &payload); err != nil {
		return 0
	}
	if v := numberValue(payload["result_credit_consumed"]); v > 0 {
		return v
	}
	if v := numberValue(payload["credits_consumed"]); v > 0 {
		return v
	}
	return 0
}

func numberValue(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}

func adjustCreditBilling(task *model.Task) int {
	bc := task.PrivateData.BillingContext
	if bc == nil || !bc.AllowCompleteAdjustment {
		return 0
	}
	actual := extractConsumedCredits(task.Data)
	if actual <= 0 {
		return 0
	}
	quotaPerUnit := bc.QuotaPerUnit
	if quotaPerUnit <= 0 {
		quotaPerUnit = common.QuotaPerUnit
	}
	return int(actual * bc.ModelPrice * quotaPerUnit * bc.GroupRatio)
}
