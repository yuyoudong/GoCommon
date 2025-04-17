package v1

import (
	"github.com/google/uuid"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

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
	// 类型：内置角色、自定义角色、角色组
	Type RoleType `json:"type,omitempty"`
	// 描述，最大长度 255
	Description string `json:"description,omitempty"`
	// 颜色
	//
	// TODO: 补充定义，如何定义一个颜色，ID or RGB
	Color string `json:"color,omitempty"`
	// 权限范围，默认为当前部门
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

// UserRoleBinding 代表用户、角色绑定关系
type UserRoleBinding struct {
	// 用户 ID
	UserID uuid.UUID `json:"user_id,omitempty"`
	// 角色 ID
	RoleID uuid.UUID `json:"role_id,omitempty"`
}

// UserRoleBindingProcessing 代表对用户、角色绑定关系的处理
type UserRoleBindingProcessing struct {
	UserRoleBinding `json:"user_role_binding,omitempty"`
	// 期望状态
	State meta_v1.ProcessingState `json:"state,omitempty"`
}

// UserPermissionBinding 代表用户、权限绑定关系
type UserPermissionBinding struct {
	// 用户 ID
	UserID uuid.UUID `json:"user_id,omitempty"`
	// 权限 ID
	PermissionID uuid.UUID `json:"permission_id,omitempty"`
}

// UserPermissionBindingProcessing 代表对用户、角色绑定关系的处理
type UserPermissionBindingProcessing struct {
	UserPermissionBinding `json:"user_role_binding,omitempty"`
	// 期望状态
	State meta_v1.ProcessingState `json:"state,omitempty"`
}
