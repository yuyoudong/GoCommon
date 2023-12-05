package middleware

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agcodes"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agerrors"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"github.com/gin-gonic/gin"
)

type Middleware interface {
	TokenInterception() gin.HandlerFunc
	SkipTokenInterception() gin.HandlerFunc
	AccessControl(resource access_control.Resource) gin.HandlerFunc
}

type MiddlewareInstance struct {
	hydra                     hydra.Hydra
	userMgm                   user_management.DrivenUserMgnt
	configurationCenterDriven configuration_center.ConfigurationCenterDriven
}

func NewMiddleware(hydra hydra.Hydra, userMgm user_management.DrivenUserMgnt, configurationCenterDriven configuration_center.ConfigurationCenterDriven) Middleware {
	return &MiddlewareInstance{
		hydra:                     hydra,
		userMgm:                   userMgm,
		configurationCenterDriven: configurationCenterDriven,
	}
}
func NewMockMiddleware(hydra hydra.Hydra, userMgm user_management.DrivenUserMgnt, configurationCenterDriven configuration_center.ConfigurationCenterDriven) Middleware {
	return &MiddlewareInstance{
		hydra:                     hydra,
		userMgm:                   userMgm,
		configurationCenterDriven: configurationCenterDriven,
	}
}

func AbortResponse(c *gin.Context, err error) {
	var code = agerrors.Code(err)
	if err == nil {
		code = agcodes.CodeNotAuthorized
	}
	c.AbortWithStatusJSON(c.Writer.Status(), ginx.HttpError{
		Code:        code.GetErrorCode(),
		Description: code.GetDescription(),
		Solution:    code.GetSolution(),
		Cause:       code.GetCause(),
		Detail:      code.GetErrorDetails(),
	})
}
