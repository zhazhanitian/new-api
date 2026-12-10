package volcengine

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// seedreamInput 是校验和组装火山生图扩展参数需要的调用方字段。
type seedreamInput struct {
	Model        string
	Size         string
	Resolution   string
	Ratio        string
	OutputFormat string
	ImageCount   int
	N            int
	Extra        json.RawMessage
}

type seedreamPublicExtra struct {
	OptimizePromptMode *string `json:"optimize_prompt_mode"`
	LayerDecomposition *bool   `json:"layer_decomposition"`
	LayerMaxImages     *int    `json:"layer_max_images"`
	TextRecognition    *bool   `json:"text_recognition"`
	Background         *string `json:"background"`
}

func seedreamKind(model string) string {
	name := strings.ToLower(strings.TrimSpace(model))
	switch {
	case strings.Contains(name, "seedream-5.5"), strings.Contains(name, "5-5-"):
		return "5.5"
	case strings.Contains(name, "5.0-pro"), strings.Contains(name, "5-0-pro"):
		return "pro"
	case strings.Contains(name, "5.0-flash"), strings.Contains(name, "5-0-flash"):
		return "flash"
	case strings.Contains(name, "4-0-"), strings.Contains(name, "seedream-4-0"):
		return "4.0"
	default:
		return ""
	}
}

func seedreamLayerRequested(extra json.RawMessage) bool {
	parsed, ok := parseSeedreamExtra(extra)
	return ok && parsed.LayerDecomposition != nil && *parsed.LayerDecomposition
}

func parseSeedreamExtra(extra json.RawMessage) (seedreamPublicExtra, bool) {
	if len(extra) == 0 || string(extra) == "null" {
		return seedreamPublicExtra{}, true
	}
	var parsed seedreamPublicExtra
	if err := json.Unmarshal(extra, &parsed); err != nil {
		return seedreamPublicExtra{}, false
	}
	return parsed, true
}

func seedreamImageCount(raw json.RawMessage) int {
	if len(raw) == 0 || string(raw) == "null" {
		return 0
	}
	var one string
	if json.Unmarshal(raw, &one) == nil && strings.TrimSpace(one) != "" {
		return 1
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		return len(many)
	}
	return 0
}

func rawJSONString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return value
	}
	return ""
}

// ValidateSeedreamImage 在任务受理前校验扁平扩展参数。
func ValidateSeedreamImage(model, size, resolution, ratio, outputFormat string, imageCount, n int, extra json.RawMessage) error {
	parsed, ok := parseSeedreamExtra(extra)
	if !ok {
		return fmt.Errorf("extra_fields is invalid")
	}
	return validateSeedreamExtra(seedreamInput{
		Model:        model,
		Size:         size,
		Resolution:   resolution,
		Ratio:        ratio,
		OutputFormat: outputFormat,
		ImageCount:   imageCount,
		N:            n,
		Extra:        extra,
	}, parsed)
}

// applySeedreamExtras 校验扁平 extra_fields，并写成火山要求的嵌套字段。
func applySeedreamExtras(r *ImageGenRequest, in seedreamInput) error {
	parsed, ok := parseSeedreamExtra(in.Extra)
	if !ok {
		return fmt.Errorf("extra_fields is invalid")
	}
	if err := validateSeedreamExtra(in, parsed); err != nil {
		return err
	}
	// 只接受扁平字段。调用方写的嵌套对象不往上游送。
	r.Background = nil
	r.LayerDecomposition = nil
	r.OptimizePromptOptions = nil
	r.LayerDecompositionOptions = nil
	if parsed.OptimizePromptMode != nil {
		mode := strings.TrimSpace(*parsed.OptimizePromptMode)
		r.OptimizePromptOptions = &ImageGenOptimizePromptOptions{Mode: mode}
	}
	if parsed.Background != nil {
		value := strings.TrimSpace(*parsed.Background)
		r.Background = &value
	}
	if parsed.LayerDecomposition != nil {
		r.LayerDecomposition = parsed.LayerDecomposition
	}
	if parsed.LayerDecomposition != nil && *parsed.LayerDecomposition {
		opts := &ImageGenLayerOptions{}
		if parsed.LayerMaxImages != nil {
			opts.MaxImages = parsed.LayerMaxImages
		}
		if parsed.TextRecognition != nil {
			opts.TextRecognition = parsed.TextRecognition
		}
		if opts.MaxImages != nil || opts.TextRecognition != nil {
			r.LayerDecompositionOptions = opts
		}
		if in.Resolution != "" {
			r.Size = canonicalSeedreamResolution(in.Resolution)
		} else {
			r.Size = "auto"
		}
	}
	return nil
}

func seedreamExtraUsed(parsed seedreamPublicExtra) bool {
	return parsed.OptimizePromptMode != nil || parsed.Background != nil || parsed.LayerDecomposition != nil ||
		parsed.LayerMaxImages != nil || parsed.TextRecognition != nil
}

func validateSeedreamExtra(in seedreamInput, parsed seedreamPublicExtra) error {
	kind := seedreamKind(in.Model)
	layer := parsed.LayerDecomposition != nil && *parsed.LayerDecomposition
	if seedreamExtraUsed(parsed) {
		if kind == "" {
			return fmt.Errorf("model does not support these image extra fields")
		}
		if err := validateOptimizePromptMode(kind, parsed.OptimizePromptMode); err != nil {
			return err
		}
		if err := validateSeedreamBackground(kind, parsed.Background, in.OutputFormat, in.ImageCount, layer); err != nil {
			return err
		}
		if err := validateSeedreamLayer(kind, in, parsed, layer); err != nil {
			return err
		}
	}
	if kind == "" {
		return nil
	}
	if err := validateSeedreamImageCount(kind, in.ImageCount, layer); err != nil {
		return err
	}
	if err := validateSeedreamPixels(kind, in.Size, layer); err != nil {
		return err
	}
	if (kind == "5.5" || kind == "pro" || kind == "flash") && in.N > 1 {
		return fmt.Errorf("this model only generates one image")
	}
	if kind == "5.5" && extraHasKey(in.Extra, "guidance_scale") {
		return fmt.Errorf("guidance_scale is not supported for this model")
	}
	return nil
}

func validateOptimizePromptMode(kind string, mode *string) error {
	if mode == nil {
		return nil
	}
	value := strings.TrimSpace(*mode)
	switch kind {
	case "pro", "4.0":
		if value != "standard" && value != "fast" {
			return fmt.Errorf("optimize_prompt_mode must be standard or fast")
		}
	case "5.5", "flash":
		if value != "standard" {
			return fmt.Errorf("optimize_prompt_mode for this model must be standard")
		}
	default:
		return fmt.Errorf("optimize_prompt_mode is not supported for this model")
	}
	return nil
}

func validateSeedreamBackground(kind string, background *string, outputFormat string, imageCount int, layer bool) error {
	if background == nil {
		return nil
	}
	if layer {
		return fmt.Errorf("layer_decomposition does not accept background")
	}
	value := strings.TrimSpace(*background)
	switch kind {
	case "5.5":
		if value != "auto" && value != "transparent" && value != "opaque" {
			return fmt.Errorf("background must be auto, transparent or opaque")
		}
	case "pro", "flash":
		if value != "transparent" && value != "opaque" {
			return fmt.Errorf("background must be transparent or opaque")
		}
	default:
		return fmt.Errorf("background is not supported for this model")
	}
	if value != "transparent" {
		return nil
	}
	format := strings.ToLower(strings.TrimSpace(outputFormat))
	if format == "jpeg" || ((kind == "pro" || kind == "flash") && format == "") {
		return fmt.Errorf("transparent background requires png output_format")
	}
	if kind == "pro" || kind == "flash" {
		if imageCount != 1 {
			return fmt.Errorf("transparent background for this model requires exactly one reference image")
		}
	}
	return nil
}

func validateSeedreamLayer(kind string, in seedreamInput, parsed seedreamPublicExtra, layer bool) error {
	if parsed.LayerDecomposition != nil && kind != "5.5" && kind != "pro" && kind != "flash" {
		return fmt.Errorf("layer_decomposition is not supported for this model")
	}
	if parsed.LayerMaxImages != nil || parsed.TextRecognition != nil {
		if kind != "5.5" {
			return fmt.Errorf("layer_max_images and text_recognition are only supported by Seedream 5.5")
		}
		if !layer {
			return fmt.Errorf("layer_max_images and text_recognition require layer_decomposition true")
		}
	}
	if !layer {
		return nil
	}
	if kind != "5.5" && kind != "pro" && kind != "flash" {
		return fmt.Errorf("layer_decomposition is not supported for this model")
	}
	if in.ImageCount != 1 {
		return fmt.Errorf("layer_decomposition requires exactly one image")
	}
	if strings.TrimSpace(in.Size) != "" {
		return fmt.Errorf("layer_decomposition does not accept pixel size")
	}
	if strings.TrimSpace(in.Ratio) != "" {
		return fmt.Errorf("layer_decomposition does not accept ratio")
	}
	if in.Resolution != "" {
		canon := canonicalSeedreamResolution(in.Resolution)
		if canon != "1K" && canon != "1.5K" && canon != "2K" {
			return fmt.Errorf("layer_decomposition resolution must be 1K, 1.5K or 2K")
		}
	}
	if parsed.LayerMaxImages != nil {
		n := *parsed.LayerMaxImages
		if n < 2 || n > 100 {
			return fmt.Errorf("layer_max_images must be between 2 and 100")
		}
	}
	return nil
}

func validateSeedreamImageCount(kind string, count int, layer bool) error {
	if layer || count == 0 {
		return nil
	}
	limit := 0
	switch kind {
	case "5.5", "pro", "flash":
		limit = 10
	case "4.0":
		limit = 14
	}
	if limit > 0 && count > limit {
		return fmt.Errorf("this model accepts at most %d reference images", limit)
	}
	return nil
}

func validateSeedreamPixels(kind, size string, layer bool) error {
	if layer {
		return nil
	}
	w, h, ok := parseWxH(size)
	if !ok {
		return nil
	}
	var maxPixels int
	switch kind {
	case "5.5":
		maxPixels = 8294400
	case "pro", "flash":
		maxPixels = 4624220
	default:
		return nil
	}
	pixels := w * h
	aspect := float64(w) / float64(h)
	if aspect < 1.0/16 || aspect > 16 {
		return fmt.Errorf("size aspect ratio must be between 1/16 and 16")
	}
	if pixels < 921600 || pixels > maxPixels {
		return fmt.Errorf("size total pixels must be between 921600 and %d", maxPixels)
	}
	return nil
}

func parseWxH(size string) (int, int, bool) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(size)), "x")
	if len(parts) != 2 {
		return 0, 0, false
	}
	w, errW := strconv.Atoi(parts[0])
	h, errH := strconv.Atoi(parts[1])
	if errW != nil || errH != nil || w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

func extraHasKey(extra json.RawMessage, key string) bool {
	if len(extra) == 0 || string(extra) == "null" {
		return false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(extra, &fields) != nil {
		return false
	}
	_, ok := fields[key]
	return ok
}
