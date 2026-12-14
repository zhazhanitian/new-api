package taskcommon

import "strings"

// GenerateAudioEnabled 读取是否生成音轨。
// 对外字段是 generate_audio。audio_generation 和 audio 仍接受，避免历史请求失效。
// 同时出现时以 generate_audio 为准。
func GenerateAudioEnabled(metadata map[string]any) (bool, bool) {
	if metadata == nil {
		return false, false
	}
	if value, ok := metadata["generate_audio"].(bool); ok {
		return value, true
	}
	if enabled, ok := enabledDisabled(metadata["audio_generation"]); ok {
		return enabled, true
	}
	if value, ok := metadata["audio"].(bool); ok {
		return value, true
	}
	return false, false
}

// PromptExtendEnabled 读取是否智能改写提示词。
// 对外字段是 prompt_extend。enhance_prompt 仍接受，避免历史请求失效。
// 同时出现时以 prompt_extend 为准。
func PromptExtendEnabled(metadata map[string]any) (bool, bool) {
	if metadata == nil {
		return false, false
	}
	if value, ok := metadata["prompt_extend"].(bool); ok {
		return value, true
	}
	return enabledDisabled(metadata["enhance_prompt"])
}

func enabledDisabled(value any) (bool, bool) {
	text, ok := value.(string)
	if !ok {
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "enabled":
		return true, true
	case "disabled":
		return false, true
	default:
		return false, false
	}
}
