package mock

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	"github.com/gin-gonic/gin"
)

func (m *Middleware) TokenInterception() gin.HandlerFunc {
	return func(c *gin.Context) {
		userInfo := &middleware.User{
			ID:   "266c6a42-6131-4d62-8f39-853e7093701c",
			Name: "admin",
		}
		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, "McMnbaTohmkidrTrrbyEl3oJRvErt7WmBHgNAt04b4U.qp4Ky3cTgadqJiKNR1At66Is2-3VcwG45KWVFgipIJ0")
		c.Next()
	}
}
