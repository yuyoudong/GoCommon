package v1

import meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"

// PermissionResource 代表权限资源
//
// 例如：
//   - 组织架构
//   - 用户信息
//   - 业务域
//
// https://confluence.aishu.cn/x/zoCyDw
type PermissionResource struct {
	meta_v1.Metadata

	// 名称
	Name string `json:"name,omitempty"`
	// 范围
	Scope PermissionResourceScope `json:"scope,omitempty"`
}

// PermissionResourceScope 代表权限资源的生效范围，全局生效还是部门内生效
type PermissionResourceScope string

const (
	// 全局
	PermissionResourceAll PermissionResourceScope = "All"
	// 部门
	PermissionResourceDepartment PermissionResourceScope = "Department"
)
