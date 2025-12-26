package auth_service

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/enum"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"github.com/gin-gonic/gin"
)

type EnumScope enum.Object

var (
	ScopeAll               = enum.New[EnumScope](1, "All", "全部")
	ScopeCurrentDepartment = enum.New[EnumScope](2, "CurrentDepartment", "本部门")
)

type EnumAction enum.Object

var (
	ActionCreate  = enum.New[EnumAction](1, "create", "创建")
	ActionUpdate  = enum.New[EnumAction](2, "update", "编辑")
	ActionRead    = enum.New[EnumAction](3, "read", "查询")
	ActionDelete  = enum.New[EnumAction](4, "delete", "删除")
	ActionImport  = enum.New[EnumAction](5, "import", "导入")
	ActionOffline = enum.New[EnumAction](6, "offline", "下线")
)

var ActionValueList = enum.Values("EnumAction")

var manageActionDict = map[string]bool{
	ActionCreate.String:  true,
	ActionUpdate.String:  true,
	ActionDelete.String:  true,
	ActionImport.String:  true,
	ActionOffline.String: true,
}

func GetScopeEn(s string) string {
	if s == ScopeAll.Display {
		return ScopeAll.String
	}
	return ScopeCurrentDepartment.String
}

func GetActionEn(s string) string {
	if s == ActionRead.Display {
		return ActionRead.String
	}
	return ActionRead.String
}

type MenuResource struct {
	ServiceName string `json:"service_name"`
	Path        string `json:"path"`
	Method      string `json:"method"`
	Action      string `json:"action"`
	Resource    string `json:"resource"`
}

// MenuResourceCheckRequest 权限请求参数
type MenuResourceCheckRequest struct {
	UserID string `json:"user_id"`
	Path   string `json:"path"`
	Method string `json:"method"`
}

// MenuResourceCheckResponse 权限请求返回结果
type MenuResourceCheckResponse struct {
	Path     string `json:"path"`
	Method   string `json:"method"`
	Action   string `json:"action"`
	Scope    string `json:"scope"`
	Resource string `json:"resource"`
	Effect   string `json:"effect"`
}

func ServiceAC(rs []*MenuResource) gin.HandlerFunc {
	return func(c *gin.Context) {
		ginx.ResOKJson(c, rs)
	}
}
