package tokenhub

const (
	ChannelName = "tokenhub"
	DefaultBase = "https://tokenhub.tencentmaas.com"
	SubmitPath  = "/v1/api/3d/submit"
	QueryPath   = "/v1/api/3d/query"
)

const (
	ModelHy3D36              = "hy-3d-3.6"
	ModelHy3D36Flash         = "hy-3d-3.6-flash"
	ModelHy3DExpress         = "hy-3d-express"
	ModelHy3DPolygenImage    = "hy-3d-polygen-image"
	ModelHy3DPolygenImage30  = "hy-3d-polygen-image-3.0"
	ModelHy3DPolygenFlashImg = "hy-3d-polygen-flash-image-3.0"
	ModelMioraT1             = "miora-3d-t1"
	ModelMiora12             = "miora-3d-1.2"
	ModelTripo35             = "tripo-3d-3.5"
	ModelTripo31             = "tripo-3d-3.1"
	ModelTripoP1             = "tripo-3d-p1"
	ModelTripoP2             = "tripo-3d-p2"
	ModelHi3D30              = "hi3d-3.0"
	ModelHi3D21              = "hi3d-2.1"
	ModelRodin25             = "rodin-gen-3d-2.5"
)

var ModelList = []string{
	ModelHy3D36,
	ModelHy3D36Flash,
	ModelHy3DExpress,
	ModelHy3DPolygenImage,
	ModelHy3DPolygenImage30,
	ModelHy3DPolygenFlashImg,
	ModelMioraT1,
	ModelMiora12,
	ModelTripo35,
	ModelTripo31,
	ModelTripoP1,
	ModelTripoP2,
	ModelHi3D30,
	ModelHi3D21,
	ModelRodin25,
}

func isSupportedModel(model string) bool {
	for _, item := range ModelList {
		if item == model {
			return true
		}
	}
	return false
}

func isHy3D36Family(model string) bool {
	return model == ModelHy3D36 || model == ModelHy3D36Flash
}

func isPolygenModel(model string) bool {
	return model == ModelHy3DPolygenImage || model == ModelHy3DPolygenImage30 || model == ModelHy3DPolygenFlashImg
}

func isMioraModel(model string) bool {
	return model == ModelMioraT1 || model == ModelMiora12
}

func isTripoModel(model string) bool {
	return model == ModelTripo35 || model == ModelTripo31 || model == ModelTripoP1 || model == ModelTripoP2
}

func isHi3DModel(model string) bool {
	return model == ModelHi3D30 || model == ModelHi3D21
}

func isCreditModel(model string) bool {
	return isSupportedModel(model) && model != ModelRodin25
}
