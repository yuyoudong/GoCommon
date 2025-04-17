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
	Category string `json:"category,omitempty"`
}

// PermissionCategory 代表权限分类
type PermissionCategory string

// 权限范围
type Scope string

const (
	ScopeAll               Scope = "All"
	ScopeCurrentDepartment Scope = "CurrentDepartment"
)

// PermissionList 代表权限列表
type PermissionList meta_v1.List[Permission]
