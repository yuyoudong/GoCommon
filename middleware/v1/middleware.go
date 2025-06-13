package v1

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/audit"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	auth_service_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/auth-service/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
)

type Middleware struct {
	hydra                     hydra.Hydra
	userMgm                   user_management.DrivenUserMgnt
	configurationCenterDriven configuration_center.Driven
	// 审计日志的日志器
	auditLogger       audit.Logger
	authServiceClient auth_service_v1.AuthServiceV1Interface
}

func NewMiddleware(
	hydra hydra.Hydra,
	userMgm user_management.DrivenUserMgnt,
	configurationCenterDriven configuration_center.Driven,
	// 审计日志的日志器
	auditLogger audit.Logger,
	authServiceClient auth_service_v1.AuthServiceV1Interface,
) middleware.Middleware {
	return &Middleware{
		hydra:                     hydra,
		userMgm:                   userMgm,
		configurationCenterDriven: configurationCenterDriven,
		auditLogger:               auditLogger,
		authServiceClient:         authServiceClient,
	}
}
