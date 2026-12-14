package doubao

import (
	"strings"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

var ModelList = []string{
	// ── Video generation (async, seedance) ──────────────────────────────
	"doubao-seedance-1-0-pro-250528",
	"doubao-seedance-1-0-lite-t2v",
	"doubao-seedance-1-0-lite-i2v",
	"doubao-seedance-1-5-pro-251215",
	"doubao-seedance-2-0-260128",
	"doubao-seedance-2-0-fast-260128",
	"doubao-seedance-2-0-mini-260615",
	"doubao-seedance-2-5-260628",
	"doubao-seedance-2-5-flash-261115",
	// BytePlus (international) equivalents
	"dreamina-seedance-2-0-260128",
	"dreamina-seedance-2-0-fast-260128",

	// ── Image generation (background goroutine, seedream) ────────────────
	// These models call a synchronous Volcengine image API wrapped as async.
	"doubao-seedream-3-0-t2i-250415",
	"doubao-seedream-4-5-t2i-250505",
	"doubao-seedream-4-5-251128",
	"doubao-seedream-5-0-t2i-250804",
	"doubao-seedream-5-5-261028",

	// ── 3D generation (async) ─────────────────────────────────────────────
	ModelSeed3D,  // doubao-seed3d-2-0-260328
	ModelHyper3D, // hyper3d-gen2-260112（影眸）
	ModelHitem3D, // hitem3d-2-0-251223（数美）
}

var ChannelName = "doubao-video"

// videoInputRatioMap 视频输入折扣比率（含视频单价 / 不含视频单价）。
// 管理员应将 ModelRatio 设置为"不含视频"的较高费率，
// 系统在检测到视频输入时自动乘以此折扣。
// doubao-* 为火山引擎（国内），dreamina-* 为 BytePlus（国际），底层同款模型，折扣比率相同。
var videoInputRatioMap = map[string]float64{
	"doubao-seedance-2-0-260128":        28.0 / 46.0, // ~0.6087
	"doubao-seedance-2-0-fast-260128":   22.0 / 37.0, // ~0.5946
	"doubao-seedance-2-0-mini-260615":   14.0 / 23.0, // ~0.6087
	"doubao-seedance-2-5-260628":        42.0 / 70.0, // 0.6；480P/720P 同价，含视频/不含视频
	"doubao-seedance-2-5-flash-261115":  28.0 / 46.0, // ~0.6087；仅 480P/720P，无 1080P/4K
	"dreamina-seedance-2-0-260128":      28.0 / 46.0, // ~0.6087 (BytePlus)
	"dreamina-seedance-2-0-fast-260128": 22.0 / 37.0, // ~0.5946 (BytePlus)
}

func GetVideoInputRatio(modelName string) (float64, bool) {
	r, ok := videoInputRatioMap[modelName]
	return r, ok
}

// resolutionRatioMap 分辨率调价比率（各分辨率单价 / 480p基准单价）。
// 管理员应将 ModelRatio 设置为 480p/720p 的基础费率，系统在检测到其他分辨率时自动乘以此比率。
// 1080P 为溢价（>1），4K 为折扣（<1）。fast、mini、2.5-flash 仅支持 480P/720P，无需配置。
var resolutionRatioMap = map[string]float64{
	"doubao-seedance-2-0-260128:1080p":   31.0 / 28.0, // ≈1.10714，1080P溢价（含视频1080P/含视频480P）
	"doubao-seedance-2-0-260128:4K":      26.0 / 46.0, // ≈0.5652，4K折扣（不含视频4K/不含视频480P）
	"doubao-seedance-2-5-260628:1080p":   46.0 / 42.0, // ≈1.09524，1080P溢价（含视频1080P/含视频480P·720P）；无 4K
	"dreamina-seedance-2-0-260128:1080p": 31.0 / 28.0, // ≈1.10714 (BytePlus 同款模型)
	"dreamina-seedance-2-0-260128:4K":    26.0 / 46.0, // ≈0.5652 (BytePlus 同款模型)
}

func GetResolutionRatio(modelName string, resolution string) (float64, bool) {
	resolution = canonicalResolutionKey(resolution)
	if resolution == "" {
		return 0, false
	}
	r, ok := resolutionRatioMap[modelName+":"+resolution]
	return r, ok
}

// canonicalResolutionKey 把调用方的 4k / 4K / 1080P 收成计费表里的 key。
// 上游分辨率仍用官方小写 4k；计费表历史 key 是 4K。
func canonicalResolutionKey(resolution string) string {
	switch strings.ToLower(strings.TrimSpace(resolution)) {
	case "4k", "2160p":
		return "4K"
	case "1080p":
		return "1080p"
	case "720p":
		return "720p"
	case "480p":
		return "480p"
	default:
		return strings.TrimSpace(resolution)
	}
}

// silentVideoRatioMap 无声视频折扣比率（无声单价 / 有声单价）。
// 管理员应将 ModelRatio 设置为有声视频费率，系统在检测到未开启音频时自动乘以此折扣。
var silentVideoRatioMap = map[string]float64{
	"doubao-seedance-1-5-pro-251215": 8.0 / 16.0, // 0.5，无声视频为有声视频半价
}

func GetSilentVideoRatio(modelName string) (float64, bool) {
	r, ok := silentVideoRatioMap[modelName]
	return r, ok
}

// billingModelName 选择查计费系数表用的模型名。
// 表的键是火山官方模型 ID。顺序是：
//  1. 请求名本身在表里，直接用，不看映射，避免改变现有火山渠道的结算。
//  2. 渠道映射把上游名指回官方 ID 时，用上游名。
//  3. 请求名是欢畅这类无尾缀 ID 时，用别名表里的官方 ID 取含视频、分辨率系数。
//
// 后台基准价仍按请求里的模型名配置，这里只决定乘哪一套系数。
func billingModelName(info *relaycommon.RelayInfo) string {
	if info == nil {
		return ""
	}
	origin := info.OriginModelName
	if hasSeedanceBillingRatio(origin) {
		return origin
	}
	if info.ChannelMeta != nil && info.IsModelMapped {
		upstream := strings.TrimSpace(info.UpstreamModelName)
		if upstream != "" && upstream != origin && hasSeedanceBillingRatio(upstream) {
			return upstream
		}
	}
	if official := officialSeedanceModel(origin); official != "" && hasSeedanceBillingRatio(official) {
		return official
	}
	return origin
}

func officialSeedanceModel(modelName string) string {
	if modelName == "" {
		return ""
	}
	if alias, ok := priceDisplayModelAliases[modelName]; ok {
		return alias
	}
	normalized := strings.ReplaceAll(modelName, ".", "-")
	if alias, ok := priceDisplayModelAliases[normalized]; ok {
		return alias
	}
	return ""
}

func hasSeedanceBillingRatio(modelName string) bool {
	if modelName == "" {
		return false
	}
	if _, ok := videoInputRatioMap[modelName]; ok {
		return true
	}
	if _, ok := silentVideoRatioMap[modelName]; ok {
		return true
	}
	prefix := modelName + ":"
	for key := range resolutionRatioMap {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// PriceDisplayTier 模型广场展示用分档（相对「后台配置的基准输入价」的倍率）。
// 实际结算仍走 EstimateBilling 的 OtherRatios，此处仅供 /api/pricing 展示。
type PriceDisplayTier struct {
	Label string  `json:"label"`
	Ratio float64 `json:"ratio"` // 乘以基准输入价得到该档展示价
}

// 无尾缀模型名 → 计费系数表中的火山官方 ID。
// 广场分档和含视频、分辨率系数都用这张表。后台基准价仍按请求里的模型名单独配置。
var priceDisplayModelAliases = map[string]string{
	"doubao-seedance-2.5":       "doubao-seedance-2-5-260628",
	"doubao-seedance-2-5":       "doubao-seedance-2-5-260628",
	"doubao-seedance-2.5-flash": "doubao-seedance-2-5-flash-261115",
	"doubao-seedance-2-5-flash": "doubao-seedance-2-5-flash-261115",
	"doubao-seedance-2.0":       "doubao-seedance-2-0-260128",
	"doubao-seedance-2-0":       "doubao-seedance-2-0-260128",
	"doubao-seedance-2.0-fast":  "doubao-seedance-2-0-fast-260128",
	"doubao-seedance-2-0-fast":  "doubao-seedance-2-0-fast-260128",
	"doubao-seedance-2.0-mini":  "doubao-seedance-2-0-mini-260615",
	"doubao-seedance-2-0-mini":  "doubao-seedance-2-0-mini-260615",
}

func resolvePriceDisplayModelName(modelName string) string {
	if modelName == "" {
		return ""
	}
	if _, ok := videoInputRatioMap[modelName]; ok {
		return modelName
	}
	if _, ok := silentVideoRatioMap[modelName]; ok {
		return modelName
	}
	if alias, ok := priceDisplayModelAliases[modelName]; ok {
		return alias
	}
	normalized := strings.ReplaceAll(modelName, ".", "-")
	if alias, ok := priceDisplayModelAliases[normalized]; ok {
		return alias
	}
	if _, ok := videoInputRatioMap[normalized]; ok {
		return normalized
	}
	return ""
}

// GetPriceDisplayTiers 返回 Seedance 类模型的分档展示表；非此类模型返回 nil。
func GetPriceDisplayTiers(modelName string) []PriceDisplayTier {
	resolved := resolvePriceDisplayModelName(modelName)
	if resolved == "" {
		return nil
	}

	if silent, ok := silentVideoRatioMap[resolved]; ok {
		return []PriceDisplayTier{
			{Label: "有声", Ratio: 1},
			{Label: "无声", Ratio: silent},
		}
	}

	videoRatio, hasVideo := videoInputRatioMap[resolved]
	if !hasVideo {
		return nil
	}

	tiers := []PriceDisplayTier{
		{Label: "不含视频 · 480P/720P", Ratio: 1},
		{Label: "含视频输入 · 480P/720P", Ratio: videoRatio},
	}

	if r1080, ok := resolutionRatioMap[resolved+":1080p"]; ok {
		tiers = append(tiers,
			PriceDisplayTier{Label: "不含视频 · 1080P", Ratio: r1080},
			PriceDisplayTier{Label: "含视频输入 · 1080P", Ratio: videoRatio * r1080},
		)
	}
	if r4k, ok := resolutionRatioMap[resolved+":4K"]; ok {
		tiers = append(tiers,
			PriceDisplayTier{Label: "不含视频 · 4K", Ratio: r4k},
			PriceDisplayTier{Label: "含视频输入 · 4K", Ratio: videoRatio * r4k},
		)
	}
	return tiers
}
