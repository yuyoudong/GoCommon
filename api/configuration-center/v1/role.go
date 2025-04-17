package v1

import meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"

// Role 代表角色
//
// https://confluence.aishu.cn/x/2w_SDw
type Role struct {
	// 元数据
	meta_v1.MetadataWithOperator
	// 角色的定义
	RoleSpec
}

// RoleSpec 代表一个角色的定义
type RoleSpec struct {
	// 名称，最大长度 128
	Name string `json:"name,omitempty"`
	// 类型：内置角色、自定义角色
	Type RoleType `json:"type,omitempty"`
	// 描述，最大长度 255
	Description string `json:"description,omitempty"`
	// 范围
	Scope Scope `json:"scope,omitempty"`
	// 图标
	//
	// Deprecated: 兼容旧版本 API
	Icon string `json:"icon,omitempty"`
	// 是否是系统默认的角色，1 代表是，0 代表不是
	//
	// Deprecated: 兼容旧版本 API
	System int `json:"System,omitempty"`
}

// RoleType 代表角色类型
type RoleType string

const (
	// RoleTypeInternal 代表内置角色。内置角色无法被创建、更新、删除。内置角色与
	// 权限的关联无法添加、删除。
	RoleTypeInternal RoleType = "Internal"
	// RoleTypeCustom 代表自定义角色
	RoleTypeCustom RoleType = "Custom"
	// RoleTypeGroup 代表角色组
	//
	// TODO: 补充说明
	RoleTypeGroup RoleType = "Group"
)

// 范围
type Scope string

const (
	ScopeAll               Scope = "All"
	ScopeCurrentDepartment Scope = "CurrentDepartment"
)
