package v1

import meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"

// Permission 代表权限
type Permission struct {
	// 元数据
	meta_v1.Metadata
	// 定义
	PermissionSpec
}

// PermissionSpec 定义一个权限
type PermissionSpec struct {
	// 名称，最大长度 128
	Name string `json:"name,omitempty"`
	// 分类，最大长度 128
	Category PermissionCategory `json:"category,omitempty"`
}

// PermissionCategory 代表权限分类
type PermissionCategory string

const (
	// 权限分类：基础权限
	PermissionCategoryBasicPermission PermissionCategory = "BasicPermission"
	// 权限分类：基础类
	PermissionCategoryBasic PermissionCategory = "Basic"
	// 权限分类：运营类
	PermissionCategoryOperation PermissionCategory = "Operation"
	// 权限分类：服务类
	PermissionCategoryService PermissionCategory = "Service"
)

// 权限范围
type Scope string

const (
	ScopeAll               Scope = "All"
	ScopeCurrentDepartment Scope = "CurrentDepartment"
)

// PermissionList 代表权限列表
type PermissionList meta_v1.List[Permission]
