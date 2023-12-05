package mock

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	"github.com/gin-gonic/gin"
)

func (m *MiddlewareInstance) AccessControl(resource access_control.Resource) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
