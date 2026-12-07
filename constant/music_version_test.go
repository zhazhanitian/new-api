package constant

import "testing"

func TestMusicModelBase(t *testing.T) {
	cases := []struct {
		model   string
		base    string
		version string
		ok      bool
	}{
		{"suno-music-v6", "suno-music", "v6", true},
		{"suno-music-v6-wild", "suno-music", "v6-wild", true},
		{"suno-music-v6-mini", "suno-music", "v6-mini", true},
		{"suno-upload-cover-v6-wild", "suno-upload-cover", "v6-wild", true},
		{"suno-add-stem-v6", "suno-add-stem", "v6", true},
		{"flowmusic-lyria-3-pro", "flowmusic", "lyria-3-pro", true},
		{"flowmusic-lyria-3.5", "flowmusic", "lyria-3.5", true},
		{"flowmusic-extend-lyria-3.5", "flowmusic-extend", "lyria-3.5", true},
		{"flowmusic-cover-lyria-3-pro", "flowmusic-cover", "lyria-3-pro", true},
		{"suno-music", "", "", false},
		{"suno-lyrics-v6", "", "", false},
		{"flowmusic-lyrics-lyria-3.5", "", "", false},
		{"flowmusic-stems-lyria-3-pro", "", "", false},
		{"pixverse-video-v6", "", "", false},
		{"suno-music-v5", "", "", false},
	}
	for _, tc := range cases {
		base, version, ok := MusicModelBase(tc.model)
		if ok != tc.ok || base != tc.base || version != tc.version {
			t.Errorf("MusicModelBase(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tc.model, base, version, ok, tc.base, tc.version, tc.ok)
		}
	}
}

func TestExpandVersionedModelIDs(t *testing.T) {
	got := ExpandVersionedModelIDs([]string{"suno-music"}, SunoMusicVersions)
	if len(got) != 3 || got[0] != "suno-music-v6" || got[1] != "suno-music-v6-wild" || got[2] != "suno-music-v6-mini" {
		t.Fatalf("expand = %#v", got)
	}
	flow := ExpandVersionedModelIDs(FlowVersionedModels, FlowMusicVersions)
	if len(flow) != len(FlowVersionedModels)*len(FlowMusicVersions) {
		t.Fatalf("flow aliases = %d", len(flow))
	}
}
