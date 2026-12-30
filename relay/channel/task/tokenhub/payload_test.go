package tokenhub

import (
	"testing"

	"github.com/QuantumNous/new-api/dto"
)

func TestBuildHy3D36ImagePayload(t *testing.T) {
	req := dto.OpenAI3DRequest{
		Model: ModelHy3D36,
		Metadata: map[string]interface{}{
			"images": []any{
				map[string]any{"url": "https://example.com/front.png"},
				map[string]any{"url": "https://example.com/left.png", "view": "left"},
			},
			"enable_pbr": true,
		},
	}
	meta := parseMetadata(req.Metadata)
	payload, err := buildSubmitPayload(ModelHy3D36, req, meta)
	if err != nil {
		t.Fatal(err)
	}
	if payload["image_url"] != "https://example.com/front.png" {
		t.Fatalf("image_url = %v", payload["image_url"])
	}
	views, ok := payload["multi_view_images"].([]map[string]string)
	if !ok || len(views) != 1 || views[0]["view_type"] != "left" {
		t.Fatalf("multi_view_images = %#v", payload["multi_view_images"])
	}
}

func TestBuildFlashMultiViewPayload(t *testing.T) {
	req := dto.OpenAI3DRequest{
		Model: ModelHy3D36Flash,
		Metadata: map[string]interface{}{
			"images": []any{
				map[string]any{"url": "https://example.com/front.png", "view": "front"},
				map[string]any{"url": "https://example.com/left.png", "view": "left"},
			},
			"geometry_only": true,
		},
	}
	meta := parseMetadata(req.Metadata)
	payload, err := buildSubmitPayload(ModelHy3D36Flash, req, meta)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["image_url"]; ok {
		t.Fatal("flash multi-view should not send image_url")
	}
	views, ok := payload["multi_view_images"].([]map[string]string)
	if !ok || len(views) != 2 || views[0]["view_type"] != "front" {
		t.Fatalf("multi_view_images = %#v", payload["multi_view_images"])
	}
	if payload["generate_type"] != "Geometry" {
		t.Fatalf("generate_type = %v", payload["generate_type"])
	}
}

func TestBuildPolygenAndRodinPayload(t *testing.T) {
	polyReq := dto.OpenAI3DRequest{
		Model: ModelHy3DPolygenFlashImg,
		Metadata: map[string]interface{}{
			"images":       []any{map[string]any{"url": "https://example.com/a.png"}},
			"face_count":   8000,
			"polygon_type": "quadrilateral",
		},
	}
	poly, err := buildSubmitPayload(ModelHy3DPolygenFlashImg, polyReq, parseMetadata(polyReq.Metadata))
	if err != nil {
		t.Fatal(err)
	}
	if poly["num_of_faces"] != 8000 || poly["polygon_type"] != "quadrilateral" {
		t.Fatalf("polygen payload = %#v", poly)
	}

	rodinReq := dto.OpenAI3DRequest{
		Model: ModelRodin25,
		Metadata: map[string]interface{}{
			"images":    []any{map[string]any{"url": "https://example.com/a.png"}},
			"mesh_mode": "quad",
			"material":  "pbr",
		},
	}
	rodin, err := buildSubmitPayload(ModelRodin25, rodinReq, parseMetadata(rodinReq.Metadata))
	if err != nil {
		t.Fatal(err)
	}
	if rodin["tier"] != "Gen-2.5-Medium" || rodin["mesh_mode"] != "Quad" || rodin["material"] != "PBR" {
		t.Fatalf("rodin payload = %#v", rodin)
	}
}

func TestParseVendorResults(t *testing.T) {
	hy := []byte(`{"status":"completed","result_credit_consumed":45,"data":[{"type":"glb","url":"https://example.com/a.glb","preview_image_url":"https://example.com/a.png"}]}`)
	info, err := parseTaskResult(hy)
	if err != nil || info.Url != "https://example.com/a.glb" {
		t.Fatalf("hy parse = %#v err=%v", info, err)
	}

	tripo := []byte(`{"status":"completed","credits_consumed":40,"output":{"model_url":"https://example.com/t.glb","rendered_image_url":"https://example.com/t.png"}}`)
	info, err = parseTaskResult(tripo)
	if err != nil || info.Url != "https://example.com/t.glb" {
		t.Fatalf("tripo parse = %#v err=%v", info, err)
	}

	hi3d := []byte(`{"status":"processing"}`)
	info, err = parseTaskResult(hi3d)
	if err != nil || info.Progress != "50%" {
		t.Fatalf("hi3d parse = %#v err=%v", info, err)
	}
}
