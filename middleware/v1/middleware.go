package v1

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/audit"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/authorization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
)

type Middleware struct {
	hydra                     hydra.Hydra
	userMgm                   user_management.DrivenUserMgnt
	configurationCenterDriven configuration_center.Driven
	// 审计日志的日志器
	auditLogger   audit.Logger
	authorization authorization.Authorization
}

func NewMiddleware(
	hydra hydra.Hydra,
	userMgm user_management.DrivenUserMgnt,
	configurationCenterDriven configuration_center.Driven,
	// 审计日志的日志器
	auditLogger audit.Logger,
	authorization authorization.Authorization,
) middleware.Middleware {
	return &Middleware{
		hydra:                     hydra,
		userMgm:                   userMgm,
		configurationCenterDriven: configurationCenterDriven,
		auditLogger:               auditLogger,
		authorization:             authorization,
	}
}
