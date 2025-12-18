package v1

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	auth_service "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/auth-service"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func GetUserIDFromContext(c *gin.Context) string {
	if c.Value(interception.TokenTypeClient) != nil && c.Value(interception.TokenTypeClient).(int) == interception.TokenTypeClient {
		return c.Request.Header.Get("userId")
	}
	if user, exist := c.Value(interception.InfoName).(*middleware.User); exist {
		return user.ID
	}
	return ""
}

// CheckPermission 验证用户的权限, 默认有用户ID，没有就返回false
func (m *Middleware) CheckPermission() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestPath := c.FullPath()
		//内部接口不需要
		if strings.Contains(requestPath, "/internal/") {
			c.Next()
			return
		}
		//获取用户ID
		userID := GetUserIDFromContext(c)
		if userID == "" {
			ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.AccessControlClientTokenMustHasUserId))
			return
		}
		//当前还不知道怎么处理结果
		authReq := &auth_service.MenuResourceCheckRequest{
			UserID: userID,
			Path:   requestPath,
			Method: c.Request.Method,
		}
		resp, err := m.authServiceInternalClient.MenuResourceCheck(c, authReq)
		if err != nil {
			//没有加的也允许通过
			if strings.Contains(err.Error(), "record not found") {
				c.Next()
				return
			}
			ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.AuthServiceException))
			return
		}
		//被拒绝了
		if resp.Effect == "deny" {
			if resp.Resource != "" {
				ginx.AbortResponseWithCode(c, http.StatusForbidden, errorcode.Desc(errorcode.PermissionCheckFailure, resp.Resource))
			} else {
				ginx.AbortResponseWithCode(c, http.StatusForbidden, errorcode.Desc(errorcode.AuthorizationFailure))
			}
			return
		}
		//设置范围
		c.Set(interception.PermissionScope, resp.Scope)
		c.Next()
		return
	}
}
