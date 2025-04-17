package v1

import meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"

// Role 代表角色
//
// https://confluence.aishu.cn/x/2w_SDw
type Role struct {
	// 元数据
	meta_v1.MetadataWithOperator
	// 名称，最大长度 128
	Name string `json:"name,omitempty"`
	// 类型
	Type RoleType `json:"type,omitempty"`
	// 描述，最大长度 255
	Description string `json:"description,omitempty"`
}

// RoleType 代表角色类型
type RoleType string

const (
	// RoleTypeInternal 代表内置角色。内置角色无法被创建、更新、删除。内置角色与
	// 权限的关联无法添加、删除。
	RoleTypeInternal RoleType = "Internal"
	// RoleTypeCustom 代表自定义角色
	RoleTypeCustom RoleType = "Custom"
)
