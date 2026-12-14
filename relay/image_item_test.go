package relay

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExtractImagesKeepsLayerFields(t *testing.T) {
	raw := []byte(`{
		"data": [
			{
				"url": "https://example.com/base.png",
				"z_index": 0,
				"size": "2048x2048",
				"output_format": "png",
				"background": "opaque",
				"name": "base",
				"description": "底图"
			},
			{
				"url": "https://example.com/text.png",
				"z_index": 1,
				"bounding_box": {"absolute": [1, 2, 3, 4], "normalized": [0, 0, 1000, 1000]},
				"text_recognition": {"text": "你好", "lines": [{"runs": [{"text": "你好", "style": {"bold": true, "foreground_color": "#112233"}}]}]}
			}
		]
	}`)
	items := extractImagesFromTaskData(raw)
	if len(items) != 2 {
		t.Fatalf("len = %d", len(items))
	}
	body, err := json.Marshal(items)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{`"z_index":0`, `"z_index":1`, `"name":"base"`, `"bounding_box"`, `"text_recognition"`, `"foreground_color":"#112233"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s in %s", want, text)
		}
	}
}
