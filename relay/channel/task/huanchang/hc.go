package huanchang

import (
	"strings"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

// hcSuffix 是欢畅渠道内部标记。调用方仍传无尾缀 ID，渠道映射成同名加 -hc。
// 模型列表和接口文档不出现这个尾缀。发给欢畅之前去掉。
const hcSuffix = "-hc"

func withoutHC(name string) string {
	name = strings.TrimSpace(name)
	if !strings.HasSuffix(name, hcSuffix) {
		return name
	}
	base := strings.TrimSuffix(name, hcSuffix)
	if huanchangMarked(base) {
		return base
	}
	return name
}

func huanchangMarked(name string) bool {
	name = strings.TrimSpace(name)
	for _, item := range ModelList {
		if item == name {
			return true
		}
	}
	switch name {
	case "kling-video-v3", "kling-video-v3-omni", "kling-video-v3-turbo", "MiniMax-H3":
		return true
	default:
		return false
	}
}

func isHuanchangSeedance(name string) bool {
	switch strings.TrimSpace(withoutHC(name)) {
	case "doubao-seedance-2.0",
		"doubao-seedance-2.0-fast",
		"doubao-seedance-2.0-mini",
		"doubao-seedance-2.5",
		"doubao-seedance-2.5-flash":
		return true
	default:
		return false
	}
}

// seedanceModelWithoutHC 只在名字带 -hc 时返回要发给欢畅的无尾缀 ID。
// 没有这个尾缀时返回空，火山报文仍按原来的模型名发出。
func seedanceModelWithoutHC(info *relaycommon.RelayInfo, requestModel string) string {
	names := []string{requestModel}
	if info != nil {
		names = []string{info.UpstreamModelName, info.OriginModelName, requestModel}
	}
	for _, name := range names {
		trimmed := strings.TrimSpace(name)
		base := withoutHC(trimmed)
		if base != trimmed && isHuanchangSeedance(base) {
			return base
		}
	}
	return ""
}
