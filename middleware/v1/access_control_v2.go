package v1

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware/apis"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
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
		menusName, keys, action := apis.GetMenuResourceKey(requestPath, c.Request.Method)
		//如果该接口没有设置，放过，
		if menusName == "" || action == "" {
			c.Next()
			return
		}
		//标注了，但是根据菜单名称未找到key，那可能是名称不匹配
		if len(keys) > 0 {
			log.Warnf("api: %v:%v menu name %v may changed or error signed", requestPath, c.Request.Method, menusName)
			c.Next()
			return
		}
		//当前还不知道怎么处理结果
		resp, err := m.authorization.MenuResourceEnforce(c, userID, action, keys...)
		if err != nil {
			//没有加的也允许通过
			if strings.Contains(err.Error(), "MenuResourceEnforce") {
				c.Next()
				return
			}
			ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.AuthServiceException))
			return
		}
		//被拒绝了
		if !resp.Effect {
			if menusName != "" {
				ginx.AbortResponseWithCode(c, http.StatusForbidden, errorcode.Desc(errorcode.PermissionCheckFailure, menusName))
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
