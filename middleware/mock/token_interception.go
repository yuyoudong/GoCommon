package mock

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	af_trace "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
)

func (m *MiddlewareInstance) TokenInterception() gin.HandlerFunc {
	return func(c *gin.Context) {
		var err error
		newCtx, span := af_trace.StartInternalSpan(c.Request.Context())
		defer func() { af_trace.TelemetrySpanEnd(span, err) }()
		userInfo := &middleware.User{
			ID:   "266c6a42-6131-4d62-8f39-853e7093701c",
			Name: "admin",
		}
		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, "McMnbaTohmkidrTrrbyEl3oJRvErt7WmBHgNAt04b4U.qp4Ky3cTgadqJiKNR1At66Is2-3VcwG45KWVFgipIJ0")
		af_trace.SetAttributes(newCtx, attribute.String("username", userInfo.Name))
		af_trace.SetAttributes(newCtx, attribute.String("userID", userInfo.ID))
	}
}

func (m *MiddlewareInstance) SkipTokenInterception() gin.HandlerFunc {
	return func(c *gin.Context) {
		userInfo := &middleware.User{
			ID:   "266c6a42-6131-4d62-8f39-853e7093701c",
			Name: "admin",
		}
		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, "McMnbaTohmkidrTrrbyEl3oJRvErt7WmBHgNAt04b4U.qp4Ky3cTgadqJiKNR1At66Is2-3VcwG45KWVFgipIJ0")
	}
}
