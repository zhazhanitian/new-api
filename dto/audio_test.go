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

func TestDoubaoTTSBillableCharsMatchesOfficialExamples(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{"你好，world!", 11},
		{"日本のアニメ", 8},
		{"你好", 4},
		{"world", 5},
		{"αβγ", 3},
		{"123", 3},
		{" \n", 2},
		{"<speak>你好</speak>", 19},
	}
	for _, tc := range cases {
		if got := DoubaoTTSBillableChars(tc.text); got != tc.want {
			t.Fatalf("%q: got %d want %d", tc.text, got, tc.want)
		}
	}
}
