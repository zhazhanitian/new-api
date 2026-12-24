package ratio_setting

import "testing"

func TestDoubaoTTSCompletionRatioIsZero(t *testing.T) {
	if got := GetCompletionRatio("doubao-seed-tts-3.0"); got != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}
