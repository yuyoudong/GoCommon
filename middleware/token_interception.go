package middleware

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	af_trace "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"net/http"
	"strings"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"
)

func (m *MiddlewareInstance) TokenInterception() gin.HandlerFunc {
	return func(c *gin.Context) {
		var err error
		newCtx, span := af_trace.StartInternalSpan(c.Request.Context())
		defer func() { af_trace.TelemetrySpanEnd(span, err) }()
		tokenID := c.GetHeader("Authorization")
		token := strings.TrimPrefix(tokenID, "Bearer ")
		if tokenID == "" || token == "" {
			c.Writer.WriteHeader(http.StatusUnauthorized)
			AbortResponse(c, errorcode.Desc(errorcode.NotAuthentication))
			return
		}
		info, err := m.hydra.Introspect(newCtx, token)
		if err != nil {
			log.WithContext(c.Request.Context()).Error("TokenInterception Introspect", zap.Error(err))
			c.Writer.WriteHeader(http.StatusBadRequest)
			AbortResponse(c, errorcode.Desc(errorcode.HydraException))
			return
		}
		if !info.Active {
			c.Writer.WriteHeader(http.StatusUnauthorized)
			AbortResponse(c, errorcode.Desc(errorcode.AuthenticationFailure))
			return
		}

		if info.VisitorID == info.ClientID {
			c.Set(interception.Token, tokenID)
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.Token, tokenID))
			c.Next()
			return
		}
		name, _, err := m.userMgm.GetUserNameByUserID(newCtx, info.VisitorID)
		if err != nil {
			log.WithContext(c.Request.Context()).Error("userMgm GetUserNameByUserID err", zap.Error(err))
			c.Writer.WriteHeader(http.StatusBadRequest)
			AbortResponse(c, errorcode.Desc(errorcode.GetUserInfoFailure))
			return
		}
		userInfo := &User{ID: info.VisitorID, Name: name}
		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, tokenID)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.InfoName, userInfo))
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.Token, tokenID))
		c.Next()
	}
}

func (m *MiddlewareInstance) SkipTokenInterception() gin.HandlerFunc {
	return func(c *gin.Context) {
		var err error
		newCtx, span := af_trace.StartInternalSpan(c.Request.Context())
		defer func() { af_trace.TelemetrySpanEnd(span, err) }()
		userInfo := &User{
			ID:   "266c6a42-6131-4d62-8f39-853e7093701c",
			Name: "admin",
		}
		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, "McMnbaTohmkidrTrrbyEl3oJRvErt7WmBHgNAt04b4U.qp4Ky3cTgadqJiKNR1At66Is2-3VcwG45KWVFgipIJ0")
		af_trace.SetAttributes(newCtx, attribute.String("username", userInfo.Name))
		af_trace.SetAttributes(newCtx, attribute.String("userID", userInfo.ID))
	}
}

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
