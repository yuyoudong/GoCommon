package built_in

type Platform int32

const (
	NONE           Platform = 0
	NormalPlatform Platform = 1 << (iota - 1)
	DataResourceManagementPlatform
	CognitiveApplicationPlatform
)
