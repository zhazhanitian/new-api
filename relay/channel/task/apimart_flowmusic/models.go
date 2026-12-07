package apimart_flowmusic

import "github.com/QuantumNous/new-api/constant"

func init() {
	ModelList = append(ModelList, constant.ExpandVersionedModelIDs(constant.FlowVersionedModels, constant.FlowMusicVersions)...)
}

var ModelList = []string{
	"flowmusic",
	"flowmusic-lyrics",
	"flowmusic-extend",
	"flowmusic-replace",
	"flowmusic-cover",
	"flowmusic-stems",
	"flowmusic-upload",
	"flowmusic-download",
	"flowmusic-video",
}

var ChannelName = "apimart-flowmusic"
