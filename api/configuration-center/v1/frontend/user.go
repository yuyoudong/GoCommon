package frontend

import (
	configuration_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/configuration-center/v1"
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
	meta_v1_frontend "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1/frontend"
)

// User 代表用户及其关联的资源
type User struct {
	// 元数据
	meta_v1_frontend.MetadataWithOperator
	// 定义
	configuration_center_v1.UserSpec
	// 所属部门路径
	ParentDeps []string `json:"parent_deps,omitempty"`
	// 关联的角色
	Roles []configuration_center_v1.Role `json:"roles,omitempty"`
	// 关联的角色组
	RoleGroups []configuration_center_v1.RoleGroup `json:"role_groups,omitempty"`
	// 关联的权限
	Permissions []configuration_center_v1.Permission `json:"permissions,omitempty"`
}

// UserList 代表角色列表，及其关联的资源
type UserList meta_v1.List[User]
