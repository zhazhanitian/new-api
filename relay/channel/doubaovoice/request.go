package doubaovoice

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/gin-gonic/gin"
)

const maxTextRunes = 10000

type outputFormat struct {
	Format     string `json:"format,omitempty"`
	SampleRate int    `json:"sample_rate,omitempty"`
	BitRate    int    `json:"bit_rate,omitempty"`
}

type voiceSettings struct {
	Speed           *float64 `json:"speed,omitempty"`
	Volume          *float64 `json:"volume,omitempty"`
	Pitch           *int     `json:"pitch,omitempty"`
	Instructions    []string `json:"instructions,omitempty"`
	SimilarityBoost *bool    `json:"similarity_boost,omitempty"`
	FidelityBoost   *bool    `json:"fidelity_boost,omitempty"`
	DialectBoost    *bool    `json:"dialect_boost,omitempty"`
}

type ttsRequest struct {
	Text                         string          `json:"text,omitempty"`
	SSML                         string          `json:"ssml,omitempty"`
	ModelID                      string          `json:"model_id,omitempty"`
	LanguageCode                 string          `json:"language_code,omitempty"`
	OutputFormat                 *outputFormat   `json:"output_format,omitempty"`
	VoiceSettings                *voiceSettings  `json:"voice_settings,omitempty"`
	EnableSubtitle               *bool           `json:"enable_subtitle,omitempty"`
	PronunciationDictionary      json.RawMessage `json:"pronunciation_dictionary,omitempty"`
	SessionID                    string          `json:"session_id,omitempty"`
	Watermark                    json.RawMessage `json:"watermark,omitempty"`
	TextNormalization            *bool           `json:"text_normalization,omitempty"`
	EnableMarkdownFilter         *bool           `json:"enable_markdown_filter,omitempty"`
	EnableInlineTag              *bool           `json:"enable_inline_tag,omitempty"`
	MaxLengthToFilterParenthesis *int            `json:"max_length_to_filter_parenthesis,omitempty"`
	SilenceDuration              *int            `json:"silence_duration,omitempty"`
}

type speechInput struct {
	dto.AudioRequest
	Instructions                 json.RawMessage `json:"instructions"`
	Text                         string          `json:"text"`
	SSML                         string          `json:"ssml"`
	LanguageCode                 string          `json:"language_code"`
	OutputFormat                 *outputFormat   `json:"output_format"`
	VoiceSettings                *voiceSettings  `json:"voice_settings"`
	EnableSubtitle               *bool           `json:"enable_subtitle"`
	PronunciationDictionary      json.RawMessage `json:"pronunciation_dictionary"`
	SessionID                    string          `json:"session_id"`
	Watermark                    json.RawMessage `json:"watermark"`
	TextNormalization            *bool           `json:"text_normalization"`
	EnableMarkdownFilter         *bool           `json:"enable_markdown_filter"`
	EnableInlineTag              *bool           `json:"enable_inline_tag"`
	MaxLengthToFilterParenthesis *int            `json:"max_length_to_filter_parenthesis"`
	SilenceDuration              *int            `json:"silence_duration"`
}

func buildTTSRequest(c *gin.Context, request dto.AudioRequest, upstreamModel string) (voiceID string, format string, body []byte, subtitle bool, err error) {
	input := speechInput{AudioRequest: request}
	if c != nil {
		if unmarshalErr := common.UnmarshalBodyReusable(c, &input); unmarshalErr != nil {
			return "", "", nil, false, unmarshalErr
		}
	}

	voiceID = strings.TrimSpace(input.Voice)
	if voiceID == "" {
		return "", "", nil, false, fmt.Errorf("voice is required")
	}

	text := strings.TrimSpace(input.Text)
	if text == "" {
		text = strings.TrimSpace(input.AudioRequest.Text)
	}
	ssml := strings.TrimSpace(input.SSML)
	if ssml == "" {
		ssml = strings.TrimSpace(input.AudioRequest.SSML)
	}
	if text == "" && ssml == "" {
		return "", "", nil, false, fmt.Errorf("text or ssml is required")
	}
	if text != "" && ssml != "" {
		return "", "", nil, false, fmt.Errorf("text and ssml cannot both be set")
	}
	if text != "" && utf8.RuneCountInString(text) > maxTextRunes {
		return "", "", nil, false, fmt.Errorf("text exceeds %d characters", maxTextRunes)
	}

	format, err = normalizeFormat(input.OutputFormat)
	if err != nil {
		return "", "", nil, false, err
	}

	modelID := strings.TrimSpace(upstreamModel)
	if modelID == "" {
		modelID = ModelTTS30
	}

	settings := input.VoiceSettings
	if err = validateVoiceSettings(settings); err != nil {
		return "", "", nil, false, err
	}

	out := input.OutputFormat
	if out == nil {
		out = &outputFormat{}
	}
	out.Format = format
	if err = validateOutputFormat(format, out); err != nil {
		return "", "", nil, false, err
	}
	if input.SilenceDuration != nil && (*input.SilenceDuration < 0 || *input.SilenceDuration > 30000) {
		return "", "", nil, false, fmt.Errorf("silence_duration must be between 0 and 30000")
	}

	subtitle = input.EnableSubtitle != nil && *input.EnableSubtitle
	req := ttsRequest{
		Text:                         text,
		SSML:                         ssml,
		ModelID:                      modelID,
		LanguageCode:                 input.LanguageCode,
		OutputFormat:                 out,
		VoiceSettings:                settings,
		EnableSubtitle:               input.EnableSubtitle,
		PronunciationDictionary:      input.PronunciationDictionary,
		SessionID:                    input.SessionID,
		Watermark:                    input.Watermark,
		TextNormalization:            input.TextNormalization,
		EnableMarkdownFilter:         input.EnableMarkdownFilter,
		EnableInlineTag:              input.EnableInlineTag,
		MaxLengthToFilterParenthesis: input.MaxLengthToFilterParenthesis,
		SilenceDuration:              input.SilenceDuration,
	}
	body, err = json.Marshal(req)
	return voiceID, format, body, subtitle, err
}

func validateVoiceSettings(settings *voiceSettings) error {
	if settings == nil {
		return nil
	}
	if settings.Speed != nil && (*settings.Speed < 0.5 || *settings.Speed > 2) {
		return fmt.Errorf("speed must be between 0.5 and 2")
	}
	if settings.Volume != nil && (*settings.Volume < 0.5 || *settings.Volume > 2) {
		return fmt.Errorf("volume must be between 0.5 and 2")
	}
	if settings.Pitch != nil && (*settings.Pitch < -12 || *settings.Pitch > 12) {
		return fmt.Errorf("pitch must be between -12 and 12")
	}
	return nil
}

func validateOutputFormat(format string, out *outputFormat) error {
	if out == nil {
		return nil
	}
	if out.SampleRate != 0 {
		if format == "ogg_opus" {
			if out.SampleRate != 48000 {
				return fmt.Errorf("ogg_opus sample_rate must be 48000")
			}
		} else {
			switch out.SampleRate {
			case 8000, 16000, 22050, 24000, 32000, 44100, 48000:
			default:
				return fmt.Errorf("sample_rate is not supported")
			}
		}
	}
	if format == "pcm" {
		out.BitRate = 0
		return nil
	}
	if out.BitRate != 0 && out.BitRate != 64000 && out.BitRate != 160000 {
		return fmt.Errorf("bit_rate must be 64000 or 160000")
	}
	if format == "mp3" && out.SampleRate == 8000 && out.BitRate == 160000 {
		return fmt.Errorf("mp3 at 8000 Hz only supports bit_rate 64000")
	}
	return nil
}

func normalizeFormat(out *outputFormat) (string, error) {
	format := ""
	if out != nil {
		format = strings.ToLower(strings.TrimSpace(out.Format))
	}
	switch format {
	case "", "mp3":
		return "mp3", nil
	case "pcm":
		return "pcm", nil
	case "ogg_opus":
		return "ogg_opus", nil
	default:
		return "", fmt.Errorf("output_format.format must be mp3, pcm or ogg_opus")
	}
}

func contentTypeFor(format string) string {
	switch format {
	case "pcm":
		return "audio/pcm"
	case "ogg_opus":
		return "audio/ogg"
	default:
		return "audio/mpeg"
	}
}
