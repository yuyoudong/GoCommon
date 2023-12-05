package mock

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
)

type MiddlewareInstance struct {
	hydra                     hydra.Hydra
	userMgm                   user_management.DrivenUserMgnt
	configurationCenterDriven configuration_center.ConfigurationCenterDriven
}

func NewMiddleware(hydra hydra.Hydra, userMgm user_management.DrivenUserMgnt, configurationCenterDriven configuration_center.ConfigurationCenterDriven) middleware.Middleware {
	return &MiddlewareInstance{
		hydra:                     hydra,
		userMgm:                   userMgm,
		configurationCenterDriven: configurationCenterDriven,
	}
}
