package v1

import (
	"github.com/google/uuid"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// RoleGroup 代表角色组
type RoleGroup struct {
	// 元数据
	meta_v1.MetadataWithOperator
	// 定义
	RoleGroupSpec
}

// RoleGroupSpec 代表一个角色组的定义
type RoleGroupSpec struct {
	// 名称，最大长度 128
	Name string `json:"name,omitempty"`
	// 描述，最大长度 255
	Description string `json:"description,omitempty"`
}

// RoleGroupList 代表角色组列表
type RoleGroupList meta_v1.List[RoleGroup]

// RoleGroupRoleBinding 定义角色组、角色绑定关系
type RoleGroupRoleBinding struct {
	// 角色组 ID
	RoleGroupID uuid.UUID `json:"role_group_id,omitempty"`
	// 角色 ID
	RoleID uuid.UUID `json:"role_id,omitempty"`
}

// RoleGroupRoleBindingProcessing 代表对角色组、角色绑定关系的处理
type RoleGroupRoleBindingProcessing struct {
	RoleGroupRoleBinding
	// 期望状态
	State meta_v1.ProcessingState `json:"state,omitempty"`
}

// RoleGroupRoleBindingBatchProcessing 代表对角色组、角色绑定关系的批处理
type RoleGroupRoleBindingBatchProcessing struct {
	// 角色组 ID 列表，非空时作为默认值
	RoleGroups uuid.UUIDs `json:"role_groups,omitempty"`
	// 角色 ID 列表，非空时作为默认值
	Roles uuid.UUIDs `json:"roles,omitempty"`
	// 期望绑定关系是否存在，非空时作为默认值
	State meta_v1.ProcessingState `json:"state,omitempty"`
	// 角色组、角色绑定关系列表
	Bindings []RoleGroupRoleBindingProcessing `json:"bindings,omitempty"`
}
