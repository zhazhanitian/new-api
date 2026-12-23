package dto

import "testing"

func TestBillableTextUsesOfficialDoubaoFields(t *testing.T) {
	req := &AudioRequest{
		Model: "doubao-seed-tts-3.0",
		Input: "input-text",
		Text:  "spoken-text",
	}
	if got := req.GetTokenCountMeta().CombineText; got != "spoken-text" {
		t.Fatalf("got %q", got)
	}

	req.Text = ""
	req.SSML = "<speak>你好</speak>"
	if got := req.GetTokenCountMeta().CombineText; got != "<speak>你好</speak>" {
		t.Fatalf("got %q", got)
	}

	req.SSML = ""
	if got := req.GetTokenCountMeta().CombineText; got != "" {
		t.Fatalf("input should be ignored, got %q", got)
	}

	other := &AudioRequest{Model: "tts-1", Input: "hello", Text: "ignored"}
	if got := other.GetTokenCountMeta().CombineText; got != "hello" {
		t.Fatalf("got %q", got)
	}
}
