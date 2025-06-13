package v1

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	authServiceV1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

// ParserAction 从gin.Context中获取action
func ParserAction(rs []access_control.PermissionResource) func(c *gin.Context) authServiceV1.Action {
	return func(c *gin.Context) authServiceV1.Action {

		URL := c.Request.URL.Path
		method := c.Request.Method
		for _, resource := range rs {
			if resource.Path == URL && resource.Method == method {
				return authServiceV1.Action(resource.Action)
			}
		}
		return ""
	}
}

func GetUserIDFromContext(c *gin.Context) string {
	if c.Value(interception.TokenTypeClient) != nil && c.Value(interception.TokenTypeClient).(int) == interception.TokenTypeClient {
		return c.Request.Header.Get("userId")
	}
	if user, exist := c.Value(interception.InfoName).(*middleware.User); exist {
		return user.ID
	}
	return ""
}

// AccessControlV2 验证用户的权限
func (m *Middleware) AccessControlV2(ap func(c *gin.Context) authServiceV1.Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		URL := c.Request.URL.Path
		//内部接口不需要
		if strings.Contains(URL, "/internal/") {
			return
		}
		//不相干的接口也不需要验证
		action := ap(c)
		if action == "" {
			return
		}
		//获取用户ID
		userID := GetUserIDFromContext(c)
		if userID == "" {
			ginx.AbortResponseWithCode(c, http.StatusBadRequest, errorcode.Desc(errorcode.AccessControlClientTokenMustHasUserId))
		}
		//调用auth接口，验证
		authReq := []authServiceV1.EnforceRequest{
			{
				Subject: authServiceV1.Subject{
					ID:   userID,
					Type: authServiceV1.SubjectUser,
				},
				Object: authServiceV1.Object{
					ID:   URL + "." + c.Request.Method,
					Type: authServiceV1.ObjectTypePermissionResource,
				},
				Action: action,
			},
		}
		//当前还不知道怎么处理结果
		_, err := m.authServiceClient.Enforce(c, authReq)
		if err != nil {
			return
		}
	}
}
