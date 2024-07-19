package built_in

const (
	NONE           int32 = 0
	NormalPlatform int32 = 1 << (iota - 1)
	DataResourceManagementPlatform
	CognitiveApplicationPlatform
)
