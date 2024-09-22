package middleware

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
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
	ID       string                     `json:"id"`
	Name     string                     `json:"name"`
	UserType int                        `json:"user_type"`
	OrgInfos []*user_management.DepInfo `json:"org_info"`
}

const VirtualEngineApp = "af-virtual-engine-gateway"

// var PathResourceMap = make(map[string]string)
// var PathDisableList []string = []string{"/api/configuration-center/v1/apps"}
// var PathEnableList []string = []string{
// 	"/api/demand-management",
// 	"/api/task-center/v1",
// 	"/api/business-grooming/v1",
// 	"/api/data-subject/v1",
// 	"/api/standardization/v1",
// 	"/api/data-view/v1",
// 	"/api/indicator-management/v1",
// 	"/api/data-application-service/v1",
// 	"/data-application-gateway",
// 	"/api/data-catalog/v1",
// 	"/api/configuration-center/v1",
// }

// func init() {
// 	PathResourceMap["/api/demand-management"] = "demand_task"
// 	PathResourceMap["/api/task-center/v1"] = "demand_task"
// 	PathResourceMap["/api/business-grooming/v1"] = "business_grooming"
// 	PathResourceMap["/api/standardization/v1"] = "standardization"
// 	PathResourceMap["/api/data-subject/v1"] = "standardization"
// 	PathResourceMap["/api/data-view/v1"] = "resource_management"
// 	PathResourceMap["/api/indicator-management/v1"] = "resource_management"
// 	PathResourceMap["/api/data-application-service/v1"] = "resource_management"
// 	PathResourceMap["/data-application-gateway"] = "resource_management"
// 	PathResourceMap["/api/data-catalog/v1"] = "resource_management"
// 	PathResourceMap["/api/configuration-center/v1"] = "configuration_center"
// }
