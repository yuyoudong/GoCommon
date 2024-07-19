package built_in

const (
	NONE                           int32 = 0
	NormalPlatform                 int32 = 1 << (iota - 1) // 常规平台
	DataResourceManagementPlatform                         // 数据资源管理平台
	CognitiveApplicationPlatform                           // 认知应用平台
)
