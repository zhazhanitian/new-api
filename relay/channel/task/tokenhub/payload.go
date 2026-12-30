package tokenhub

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
)

func parseMetadata(meta map[string]interface{}) *dto.OpenAI3DMetadata {
	if meta == nil {
		return &dto.OpenAI3DMetadata{}
	}
	b, _ := common.Marshal(meta)
	var m dto.OpenAI3DMetadata
	_ = common.Unmarshal(b, &m)
	return &m
}

func extractBase64(dataURI string) string {
	if idx := strings.Index(dataURI, ","); idx >= 0 {
		return dataURI[idx+1:]
	}
	return dataURI
}

func isDataURI(url string) bool {
	return strings.HasPrefix(url, "data:")
}

func isHTTPURL(url string) bool {
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

func copyExtra(dst map[string]any, src map[string]interface{}, keys ...string) {
	if src == nil {
		return
	}
	for _, key := range keys {
		if v, ok := src[key]; ok && v != nil {
			dst[key] = v
		}
	}
}

func firstImage(images []dto.Image3D) (dto.Image3D, bool) {
	if len(images) == 0 {
		return dto.Image3D{}, false
	}
	return images[0], true
}

func splitFrontAndViews(images []dto.Image3D) (front dto.Image3D, views []dto.Image3D, ok bool) {
	if len(images) == 0 {
		return dto.Image3D{}, nil, false
	}
	frontIdx := 0
	for i, img := range images {
		if img.View == "" || strings.EqualFold(img.View, "front") {
			frontIdx = i
			break
		}
	}
	front = images[frontIdx]
	for i, img := range images {
		if i == frontIdx {
			continue
		}
		views = append(views, img)
	}
	return front, views, true
}

func setImageFields(payload map[string]any, img dto.Image3D) {
	if isDataURI(img.URL) {
		payload["image_base64"] = extractBase64(img.URL)
		return
	}
	payload["image_url"] = img.URL
}

func generateTypeFromMeta(meta *dto.OpenAI3DMetadata) string {
	if meta.GeometryOnly != nil && *meta.GeometryOnly {
		return "Geometry"
	}
	if strings.EqualFold(meta.GenerateMode, "geometry") {
		return "Geometry"
	}
	return "Normal"
}

func buildSubmitPayload(modelName string, req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata) (map[string]any, error) {
	if !isSupportedModel(modelName) {
		return nil, fmt.Errorf("unsupported TokenHub 3D model: %s", modelName)
	}
	switch {
	case modelName == ModelHy3D36:
		return buildHy3D36Payload(modelName, req, meta, false)
	case modelName == ModelHy3D36Flash:
		return buildHy3D36Payload(modelName, req, meta, true)
	case modelName == ModelHy3DExpress:
		return buildExpressPayload(modelName, meta)
	case isPolygenModel(modelName):
		return buildPolygenPayload(modelName, meta)
	case isMioraModel(modelName):
		return buildMioraPayload(modelName, meta)
	case isTripoModel(modelName):
		return buildTripoPayload(modelName, req, meta)
	case isHi3DModel(modelName):
		return buildHi3DPayload(modelName, req, meta)
	case modelName == ModelRodin25:
		return buildRodinPayload(modelName, req, meta)
	default:
		return nil, fmt.Errorf("unsupported TokenHub 3D model: %s", modelName)
	}
}

func buildHy3D36Payload(modelName string, req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata, flash bool) (map[string]any, error) {
	hasPrompt := strings.TrimSpace(meta.Prompt) != ""
	hasImages := len(meta.Images) > 0
	if hasPrompt == hasImages {
		return nil, fmt.Errorf("%s requires prompt or images, and they cannot be used together", modelName)
	}

	payload := map[string]any{"model": modelName}
	if hasPrompt {
		payload["prompt"] = meta.Prompt
	} else if flash && (len(meta.Images) > 1 || hasAnyView(meta.Images)) {
		views := make([]map[string]string, 0, len(meta.Images))
		for i, img := range meta.Images {
			if isDataURI(img.URL) {
				return nil, fmt.Errorf("%s multi_view_images only accepts image URLs", modelName)
			}
			view := img.View
			if view == "" {
				if i == 0 {
					view = "front"
				} else {
					return nil, fmt.Errorf("%s multi-view images require view", modelName)
				}
			}
			views = append(views, map[string]string{
				"view_type":      view,
				"view_image_url": img.URL,
			})
		}
		payload["multi_view_images"] = views
	} else {
		front, views, _ := splitFrontAndViews(meta.Images)
		setImageFields(payload, front)
		if len(views) > 0 {
			mv := make([]map[string]string, 0, len(views))
			for _, img := range views {
				if isDataURI(img.URL) {
					return nil, fmt.Errorf("%s multi_view_images only accepts image URLs", modelName)
				}
				view := img.View
				if view == "" {
					return nil, fmt.Errorf("%s multi-view images require view", modelName)
				}
				mv = append(mv, map[string]string{
					"view_type":      view,
					"view_image_url": img.URL,
				})
			}
			payload["multi_view_images"] = mv
		}
	}

	copyExtra(payload, req.Metadata, "style", "seam_less", "tex_res", "tex_fmt", "bake_lighting", "ao_strength", "face_strict_mode", "render_preview")
	payload["generate_type"] = generateTypeFromMeta(meta)
	if meta.FaceCount != nil {
		payload["face_count"] = *meta.FaceCount
	}
	if meta.EnablePBR != nil {
		payload["enable_pbr"] = *meta.EnablePBR
	}
	if meta.FileFormat != "" {
		payload["result_format"] = strings.ToUpper(meta.FileFormat)
	}
	return payload, nil
}

func hasAnyView(images []dto.Image3D) bool {
	for _, img := range images {
		if img.View != "" {
			return true
		}
	}
	return false
}

func buildExpressPayload(modelName string, meta *dto.OpenAI3DMetadata) (map[string]any, error) {
	hasPrompt := strings.TrimSpace(meta.Prompt) != ""
	hasImages := len(meta.Images) > 0
	if hasPrompt == hasImages {
		return nil, fmt.Errorf("%s requires prompt or images, and they cannot be used together", modelName)
	}
	payload := map[string]any{"model": modelName}
	if hasPrompt {
		payload["prompt"] = meta.Prompt
	} else {
		setImageFields(payload, meta.Images[0])
	}
	if meta.EnablePBR != nil {
		payload["enable_pbr"] = *meta.EnablePBR
	}
	if meta.GeometryOnly != nil {
		payload["enable_geometry"] = *meta.GeometryOnly
	}
	if meta.FileFormat != "" {
		payload["result_format"] = strings.ToUpper(meta.FileFormat)
	}
	return payload, nil
}

func buildPolygenPayload(modelName string, meta *dto.OpenAI3DMetadata) (map[string]any, error) {
	img, ok := firstImage(meta.Images)
	if !ok || strings.TrimSpace(img.URL) == "" {
		return nil, fmt.Errorf("%s requires metadata.images[0].url", modelName)
	}
	if !isHTTPURL(img.URL) {
		return nil, fmt.Errorf("%s requires an HTTP image URL", modelName)
	}
	payload := map[string]any{
		"model":     modelName,
		"image_url": img.URL,
	}
	if meta.FaceCount != nil {
		payload["num_of_faces"] = *meta.FaceCount
	}
	if meta.PolygonType != "" {
		payload["polygon_type"] = meta.PolygonType
	}
	return payload, nil
}

func buildMioraPayload(modelName string, meta *dto.OpenAI3DMetadata) (map[string]any, error) {
	hasPrompt := strings.TrimSpace(meta.Prompt) != ""
	hasImages := len(meta.Images) > 0
	if !hasPrompt && !hasImages {
		return nil, fmt.Errorf("%s requires prompt or images", modelName)
	}
	payload := map[string]any{"model": modelName}
	if hasImages {
		front, views, _ := splitFrontAndViews(meta.Images)
		setImageFields(payload, front)
		if len(views) > 0 {
			mv := make([]map[string]string, 0, len(views))
			for _, img := range views {
				view := img.View
				if view == "" {
					return nil, fmt.Errorf("%s multi-view images require view", modelName)
				}
				mv = append(mv, map[string]string{
					"view_type":      view,
					"view_image_url": img.URL,
				})
			}
			payload["multi_view_images"] = mv
		}
	} else {
		payload["prompt"] = meta.Prompt
	}
	if meta.GeometryOnly != nil && *meta.GeometryOnly {
		payload["generate_type"] = "Geometry"
	}
	if meta.FaceCount != nil {
		payload["face_count"] = *meta.FaceCount
	}
	if meta.EnablePBR != nil {
		payload["enable_pbr"] = *meta.EnablePBR
	}
	if meta.FileFormat != "" {
		payload["result_format"] = strings.ToUpper(meta.FileFormat)
	}
	return payload, nil
}

func buildTripoPayload(modelName string, req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata) (map[string]any, error) {
	hasPrompt := strings.TrimSpace(meta.Prompt) != ""
	hasImages := len(meta.Images) > 0
	if hasPrompt == hasImages {
		return nil, fmt.Errorf("%s requires prompt or images, and they cannot be used together", modelName)
	}
	payload := map[string]any{"model": modelName}
	if hasPrompt {
		payload["prompt"] = meta.Prompt
	} else if len(meta.Images) == 1 && meta.Images[0].View == "" {
		payload["input"] = meta.Images[0].URL
	} else {
		inputs := map[string]string{}
		for i, img := range meta.Images {
			view := img.View
			if view == "" {
				if i == 0 {
					view = "front"
				} else {
					return nil, fmt.Errorf("%s multi-view images require view", modelName)
				}
			}
			switch strings.ToLower(view) {
			case "front", "back", "left", "right":
				inputs[strings.ToLower(view)] = img.URL
			default:
				return nil, fmt.Errorf("%s only supports front/back/left/right views", modelName)
			}
		}
		if inputs["front"] == "" {
			return nil, fmt.Errorf("%s multi-view requires a front image", modelName)
		}
		payload["inputs"] = inputs
	}
	copyExtra(payload, req.Metadata,
		"negative_prompt", "image_seed", "model_seed", "enable_image_autofix", "upscale",
		"texture", "pbr", "texture_seed", "texture_alignment", "texture_quality", "texture_version",
		"delight", "auto_size", "orientation", "quad", "compress", "smart_low_poly", "generate_parts",
		"export_uv", "geometry_quality", "export_orientation",
	)
	if meta.FaceCount != nil {
		payload["face_limit"] = *meta.FaceCount
	}
	if meta.GeometryOnly != nil && *meta.GeometryOnly {
		payload["texture"] = false
		payload["pbr"] = false
	} else if meta.EnablePBR != nil {
		payload["pbr"] = *meta.EnablePBR
	}
	if strings.EqualFold(meta.PolygonType, "quadrilateral") || strings.EqualFold(meta.MeshMode, "quad") {
		payload["quad"] = true
	}
	if meta.Seed != nil {
		payload["model_seed"] = *meta.Seed
	}
	return payload, nil
}

func hi3dFormat(fileFormat string) int {
	switch strings.ToLower(fileFormat) {
	case "glb":
		return 2
	case "stl":
		return 3
	case "fbx":
		return 4
	case "usdz":
		return 5
	case "3mf":
		return 6
	default:
		return 1
	}
}

func hi3dResolution(modelName, resolution string) string {
	res := strings.TrimSpace(resolution)
	if res == "" {
		return ""
	}
	if modelName == ModelHi3D21 {
		switch res {
		case "1536", "1536fast", "1536pro":
			if res == "1536" {
				return "1536pro"
			}
			return res
		}
	}
	return res
}

func buildHi3DPayload(modelName string, req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata) (map[string]any, error) {
	if len(meta.Images) == 0 {
		if mesh, _ := req.Metadata["mesh_url"].(string); strings.TrimSpace(mesh) == "" {
			return nil, fmt.Errorf("%s requires metadata.images", modelName)
		}
	}
	payload := map[string]any{"model": modelName}
	if len(meta.Images) == 1 && (meta.Images[0].View == "" || strings.EqualFold(meta.Images[0].View, "front")) {
		setImageFields(payload, meta.Images[0])
	} else if len(meta.Images) > 0 {
		order := []string{"front", "back", "left", "right"}
		byView := map[string]string{}
		for i, img := range meta.Images {
			if isDataURI(img.URL) {
				return nil, fmt.Errorf("%s multi_images only accepts image URLs", modelName)
			}
			view := strings.ToLower(img.View)
			if view == "" {
				if i >= len(order) {
					return nil, fmt.Errorf("%s supports at most 4 images", modelName)
				}
				view = order[i]
			}
			byView[view] = img.URL
		}
		var images []string
		var bits strings.Builder
		for _, view := range order {
			if url, ok := byView[view]; ok {
				images = append(images, url)
				bits.WriteByte('1')
			} else {
				bits.WriteByte('0')
			}
		}
		if len(images) == 0 {
			return nil, fmt.Errorf("%s requires front/back/left/right images", modelName)
		}
		payload["multi_images"] = images
		payload["multi_images_bit"] = bits.String()
	}
	copyExtra(payload, req.Metadata, "request_type", "shading", "mesh_url", "callback_url", "resolution")
	if meta.GeometryOnly != nil && *meta.GeometryOnly {
		payload["request_type"] = 1
	}
	if res := hi3dResolution(modelName, meta.Resolution); res != "" {
		payload["resolution"] = res
	}
	if meta.EnablePBR != nil {
		if *meta.EnablePBR {
			payload["pbr"] = 1
		} else {
			payload["pbr"] = 0
		}
	}
	if meta.FaceCount != nil {
		payload["face"] = *meta.FaceCount
	}
	if meta.FileFormat != "" {
		payload["format"] = hi3dFormat(meta.FileFormat)
	}
	return payload, nil
}

func rodinMaterial(meta *dto.OpenAI3DMetadata) string {
	switch strings.ToLower(meta.Material) {
	case "pbr":
		return "PBR"
	case "shaded":
		return "Shaded"
	case "all":
		return "All"
	case "none":
		return "None"
	case "hybrid":
		return "Hybrid"
	}
	if meta.EnablePBR != nil {
		if *meta.EnablePBR {
			return "PBR"
		}
		return "None"
	}
	return ""
}

func rodinMeshMode(meta *dto.OpenAI3DMetadata) string {
	if strings.EqualFold(meta.MeshMode, "quad") || strings.EqualFold(meta.PolygonType, "quadrilateral") {
		return "Quad"
	}
	if strings.EqualFold(meta.MeshMode, "raw") || strings.EqualFold(meta.PolygonType, "triangle") {
		return "Raw"
	}
	return ""
}

func rodinTier(req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata) string {
	if req.Metadata != nil {
		if tier, ok := req.Metadata["tier"].(string); ok && strings.TrimSpace(tier) != "" {
			return strings.TrimSpace(tier)
		}
	}
	switch strings.ToLower(meta.QualityLevel) {
	case "high":
		return "Gen-2.5-High"
	case "low":
		return "Gen-2.5-Low"
	case "extra-low", "extreme-low":
		return "Gen-2.5-Extreme-Low"
	case "extreme-high":
		return "Gen-2.5-Extreme-High"
	default:
		return "Gen-2.5-Medium"
	}
}

func buildRodinPayload(modelName string, req dto.OpenAI3DRequest, meta *dto.OpenAI3DMetadata) (map[string]any, error) {
	hasPrompt := strings.TrimSpace(meta.Prompt) != ""
	hasImages := len(meta.Images) > 0
	if hasPrompt == hasImages {
		return nil, fmt.Errorf("%s requires prompt or images, and they cannot be used together", modelName)
	}
	payload := map[string]any{
		"model": modelName,
		"tier":  rodinTier(req, meta),
	}
	if hasPrompt {
		payload["prompt"] = meta.Prompt
	} else {
		if len(meta.Images) > 5 {
			return nil, fmt.Errorf("%s supports at most 5 images", modelName)
		}
		images := make([]string, 0, len(meta.Images))
		for _, img := range meta.Images {
			if !isHTTPURL(img.URL) {
				return nil, fmt.Errorf("%s requires HTTP image URLs", modelName)
			}
			images = append(images, img.URL)
		}
		payload["images"] = images
	}
	copyExtra(payload, req.Metadata,
		"soft", "detail_level", "tier", "mesh_mode", "quad_normal", "geometry_file_format",
		"texture_mode", "material", "quality", "quality_override", "addons", "TAPose",
		"preview_render", "is_symmetric", "image_label", "hd_texture", "uhd_texture",
		"is_micro", "geometry_instruct_mode", "texture_delight",
	)
	if mode := rodinMeshMode(meta); mode != "" {
		payload["mesh_mode"] = mode
	}
	if material := rodinMaterial(meta); material != "" {
		payload["material"] = material
	}
	if meta.FileFormat != "" {
		payload["geometry_file_format"] = strings.ToLower(meta.FileFormat)
	}
	if meta.FaceCount != nil {
		payload["quality_override"] = *meta.FaceCount
	}
	if meta.QualityLevel != "" {
		payload["quality"] = strings.ToLower(meta.QualityLevel)
	}
	if meta.Seed != nil {
		payload["seed"] = *meta.Seed
	}
	if meta.UseOriginalAlpha != nil {
		payload["use_original_alpha"] = *meta.UseOriginalAlpha
	}
	if meta.HdTexture != nil {
		payload["hd_texture"] = *meta.HdTexture
	}
	if meta.TaPose != nil {
		payload["TAPose"] = *meta.TaPose
	}
	if len(meta.BboxCondition) > 0 {
		payload["bbox_condition"] = meta.BboxCondition
	}
	if meta.Addons != "" {
		payload["addons"] = []string{meta.Addons}
	}
	payload["tier"] = rodinTier(req, meta)
	return payload, nil
}
