package v1

import (
	"context"
	"net/http"
	"strings"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra"
	af_trace "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

func (m *Middleware) TokenInterception() gin.HandlerFunc {
	return func(c *gin.Context) {
		var err error
		newCtx, span := af_trace.StartInternalSpan(c.Request.Context())
		defer func() { af_trace.TelemetrySpanEnd(span, err) }()
		tokenID := c.GetHeader("Authorization")
		token := strings.TrimPrefix(tokenID, "Bearer ")
		if tokenID == "" || token == "" {
			ginx.AbortResponseWithCode(c, http.StatusUnauthorized, errorcode.Desc(errorcode.NotAuthentication))
			return
		}
		info, err := m.hydra.Introspect(newCtx, token)
		if err != nil {
			log.WithContext(c.Request.Context()).Error("TokenInterception Introspect", zap.Error(err))
			ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.HydraException))
			return
		}
		if !info.Active {
			ginx.AbortResponseWithCode(c, http.StatusUnauthorized, errorcode.Desc(errorcode.AuthenticationFailure))
			return
		}

		// 保存 Bearer token 用于身份认证
		interception.SetGinContextWithBearerToken(c, token)

		if info.VisitorID == info.ClientID || info.VisitorTyp == hydra.App {

			// 根据名称判断是不是虚拟化引擎的内部账号，如果是，后面不检查权限
			client_name, err := m.hydra.GetClientNameById(newCtx, info.VisitorID)
			if err != nil {
				log.WithContext(c.Request.Context()).Error("TokenInterception GetUserFromHydarWrong", zap.Error(err))
				ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.HydraException))
				return
			}
			if client_name == middleware.VirtualEngineApp {
				c.Set(interception.Token, tokenID)
				c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.Token, tokenID))
				c.Set(interception.TokenType, interception.TokenTypeClient)
				c.Next()
				return
			}

			var id, name string
			// 查看是否是AF应用中创建的账号
			appinfo, err := m.configurationCenterDriven.GetAppsByAccountId(newCtx, info.VisitorID)
			if err != nil {
				log.WithContext(c.Request.Context()).Error("configuration GetAppsByAccountId err", zap.Error(err))
				ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.GetAppInfoFailure))
				return
			}
			id = appinfo.ID
			name = appinfo.Name

			// 如果应用没有查到就是proton部署控制台建的账号
			if appinfo.ID == "" {
				userInfo, err := m.userMgm.GetAppInfo(c, info.VisitorID)
				if err != nil {
					log.WithContext(c.Request.Context()).Error("TokenInterception userMgm GetAppInfo", zap.Error(err))
					ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.GetProtonAppInfoFailure))
					return
				}
				id = userInfo.ID
				name = userInfo.Name
			}

			userInfo := &middleware.User{ID: id, Name: name, UserType: interception.TokenTypeClient}
			// 保存访问者到 Context 用于鉴权
			interception.SetGinContextWithAuthServiceSubject(c, &v1.Subject{Type: v1.SubjectAPP, ID: userInfo.ID})
			c.Set(interception.InfoName, userInfo)
			c.Set(interception.Token, tokenID)
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.InfoName, userInfo))
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.Token, tokenID))
			c.Set(interception.TokenType, interception.TokenTypeClient)
			c.Next()
			return
		}
		name, _, depInfos, err := m.userMgm.GetUserNameByUserID(newCtx, info.VisitorID)
		if err != nil {
			log.WithContext(c.Request.Context()).Error("userMgm GetUserNameByUserID err", zap.Error(err))
			ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.GetUserInfoFailure))
			return
		}
		userInfo := &middleware.User{ID: info.VisitorID, Name: name, OrgInfos: depInfos, UserType: interception.TokenTypeUser}
		// 保存访问者到 Context 用于鉴权
		interception.SetGinContextWithAuthServiceSubject(c, &v1.Subject{Type: v1.SubjectUser, ID: userInfo.ID})
		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, tokenID)
		c.Set(interception.TokenType, interception.TokenTypeUser)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.InfoName, userInfo))
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.Token, tokenID))
		c.Next()
	}
}
