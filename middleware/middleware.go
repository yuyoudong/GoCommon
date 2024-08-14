package middleware

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	"github.com/gin-gonic/gin"
)

type Middleware interface {
	TokenInterception() gin.HandlerFunc
	AccessControl(resource access_control.Resource) gin.HandlerFunc
	MultipleAccessControl(resources ...access_control.Resource) gin.HandlerFunc
	AccessControlWithAccessType(accessType access_control.AccessType, resource access_control.Resource) gin.HandlerFunc
	AccessControlSkipTypeClient(resource access_control.Resource) gin.HandlerFunc
}

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
