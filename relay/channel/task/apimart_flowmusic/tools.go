package apimart_flowmusic

import "github.com/QuantumNous/new-api/constant"

// defaultVersion is Lyria 3 Pro. Clients may omit version; the gateway fills it in.
const defaultVersion = "lyria-3-pro"

// ToolDef maps one public model ID to its upstream path under /v1/music/generations.
// An empty Path is POST {base}/v1/music/generations.
// HasVersion marks tools whose version enum is lyria-3-pro (default) or lyria-3.5.
type ToolDef struct {
	Path       string
	HasVersion bool
}

var toolDefs = map[string]ToolDef{
	"flowmusic":          {Path: "", HasVersion: true},
	"flowmusic-lyrics":   {Path: "lyricsFlowMusic"},
	"flowmusic-extend":   {Path: "extendFlowMusic", HasVersion: true},
	"flowmusic-replace":  {Path: "replaceFlowMusic", HasVersion: true},
	"flowmusic-cover":    {Path: "coverFlowMusic", HasVersion: true},
	"flowmusic-stems":    {Path: "stemsFlowMusic"},
	"flowmusic-upload":   {Path: "uploadAudioFlowMusic"},
	"flowmusic-download": {Path: "downloadAudioFlowMusic"},
	"flowmusic-video":    {Path: "videoClipFlowMusic"},
}

// ResolveTool maps a public model ID to its base tool.
// flowmusic-lyria-3.5 resolves to flowmusic with embedded version lyria-3.5.
// A base tool ID resolves with an empty embedded version.
func ResolveTool(modelID string) (baseID, embeddedVersion string, def ToolDef, ok bool) {
	if base, version, alias := constant.MusicModelBase(modelID); alias {
		def, ok = toolDefs[base]
		if !ok || !def.HasVersion {
			return "", "", ToolDef{}, false
		}
		return base, version, def, true
	}
	def, ok = toolDefs[modelID]
	if !ok {
		return "", "", ToolDef{}, false
	}
	return modelID, "", def, true
}

// GetToolDef returns the ToolDef for a base tool ID or a versioned model ID.
func GetToolDef(modelID string) (ToolDef, bool) {
	_, _, def, ok := ResolveTool(modelID)
	return def, ok
}
