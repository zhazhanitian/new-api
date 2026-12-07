package constant

import "sort"

// SunoMusicVersions are the public Suno versions that can be embedded in a model ID.
// Display order is v6, v6-wild, v6-mini. Suffix matching uses the longer values first.
var SunoMusicVersions = []string{"v6", "v6-wild", "v6-mini"}

// FlowMusicVersions are the public Flow Music versions that can be embedded in a model ID.
var FlowMusicVersions = []string{"lyria-3-pro", "lyria-3.5"}

// SunoVersionedModels are the Suno tools that accept a version.
// A request may use the base ID plus a version field, or a model ID of {base}-{version}.
var SunoVersionedModels = []string{
	"suno-music",
	"suno-cover",
	"suno-extend",
	"suno-upload-cover",
	"suno-upload-extend",
	"suno-mashup",
	"suno-sample",
	"suno-replace-section",
	"suno-add-instrumental",
	"suno-add-stem",
	"suno-add-vocals",
	"suno-inspo",
	"suno-sounds",
}

// FlowVersionedModels are the Flow Music tools that accept a version.
var FlowVersionedModels = []string{
	"flowmusic",
	"flowmusic-extend",
	"flowmusic-replace",
	"flowmusic-cover",
}

var (
	sunoVersionedSet = newStringSet(SunoVersionedModels)
	flowVersionedSet = newStringSet(FlowVersionedModels)
	sunoVersionsLong = longerFirst(SunoMusicVersions)
	flowVersionsLong = longerFirst(FlowMusicVersions)
)

// MusicModelBase reports the base tool and embedded version for a versioned model ID
// such as suno-music-v6-wild or flowmusic-lyria-3.5.
// Base tool IDs and unrelated models return ok=false.
func MusicModelBase(modelID string) (base, version string, ok bool) {
	if base, version, ok = splitVersion(modelID, sunoVersionsLong); ok {
		if _, exists := sunoVersionedSet[base]; exists {
			return base, version, true
		}
	}
	if base, version, ok = splitVersion(modelID, flowVersionsLong); ok {
		if _, exists := flowVersionedSet[base]; exists {
			return base, version, true
		}
	}
	return "", "", false
}

// ExpandVersionedModelIDs returns {base}-{version} for every base and version.
func ExpandVersionedModelIDs(bases, versions []string) []string {
	out := make([]string, 0, len(bases)*len(versions))
	for _, base := range bases {
		for _, version := range versions {
			out = append(out, base+"-"+version)
		}
	}
	return out
}

func splitVersion(modelID string, versions []string) (string, string, bool) {
	for _, version := range versions {
		suffix := "-" + version
		if len(modelID) > len(suffix) && modelID[len(modelID)-len(suffix):] == suffix {
			return modelID[:len(modelID)-len(suffix)], version, true
		}
	}
	return "", "", false
}

func longerFirst(versions []string) []string {
	sorted := append([]string(nil), versions...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return len(sorted[i]) > len(sorted[j])
	})
	return sorted
}

func newStringSet(items []string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}
