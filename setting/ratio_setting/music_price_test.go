package ratio_setting

import "testing"

func TestVersionedMusicModelUsesBasePrice(t *testing.T) {
	InitRatioSettings()

	suno, ok := GetModelPrice("suno-music-v6-wild", false)
	if !ok {
		t.Fatal("suno-music-v6-wild price missing")
	}
	if suno != defaultModelPrice["suno-music"] {
		t.Fatalf("suno alias price = %v, want %v", suno, defaultModelPrice["suno-music"])
	}

	flow, ok := GetModelPrice("flowmusic-extend-lyria-3.5", false)
	if !ok {
		t.Fatal("flowmusic-extend-lyria-3.5 price missing")
	}
	if flow != defaultModelPrice["flowmusic-extend"] {
		t.Fatalf("flow alias price = %v, want %v", flow, defaultModelPrice["flowmusic-extend"])
	}

	modelPriceMap.Set("suno-music-v6", 1.23)
	t.Cleanup(func() {
		modelPriceMap.Set("suno-music-v6", defaultModelPrice["suno-music"])
	})
	overridden, ok := GetModelPrice("suno-music-v6", false)
	if !ok || overridden != 1.23 {
		t.Fatalf("explicit alias price = %v, ok=%v", overridden, ok)
	}
}
