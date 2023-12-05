package middleware

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	af_trace "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"github.com/gin-gonic/gin"
	"net/http"
)

func (m *MiddlewareInstance) AccessControl(resource access_control.Resource) gin.HandlerFunc {
	return func(c *gin.Context) {
		var err error
		newCtx, span := af_trace.StartInternalSpan(c.Request.Context())
		defer func() { af_trace.TelemetrySpanEnd(span, err) }()
		pass, err := m.distributeAccessType(newCtx, c.Request.Method, resource)
		if err != nil {
			c.Writer.WriteHeader(http.StatusBadRequest)
			AbortResponse(c, err)
			return
		}
		if !pass {
			c.Writer.WriteHeader(http.StatusForbidden)
			AbortResponse(c, errorcode.Desc(errorcode.AuthorizationFailure))
		}

		c.Next()
	}
}
func (m *MiddlewareInstance) distributeAccessType(ctx context.Context, method string, resource access_control.Resource) (bool, error) {
	switch method {
	case http.MethodGet:
		return m.configurationCenterDriven.HasAccessPermission(ctx, "", access_control.GET_ACCESS, resource)
	case http.MethodPost:
		return m.configurationCenterDriven.HasAccessPermission(ctx, "", access_control.POST_ACCESS, resource)
	case http.MethodPut:
		return m.configurationCenterDriven.HasAccessPermission(ctx, "", access_control.PUT_ACCESS, resource)
	case http.MethodDelete:
		return m.configurationCenterDriven.HasAccessPermission(ctx, "", access_control.DELETE_ACCESS, resource)
	default:
		return false, errorcode.Desc(errorcode.AccessTypeNotSupport)
	}
}
