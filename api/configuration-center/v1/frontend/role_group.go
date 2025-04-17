package frontend

import (
	configuration_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/configuration-center/v1"
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
	meta_v1_frontend "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1/frontend"
)

// RoleGroup 代表角色组及其相关数据
type RoleGroup struct {
	// 元数据
	meta_v1_frontend.MetadataWithOperator
	// 定义
	configuration_center_v1.RoleGroupSpec
	// 关联的角色
	Roles []configuration_center_v1.Role `json:"roles,omitempty"`
}

// RoleGroupList 代表角色组列表，及其关联的资源
type RoleGroupList meta_v1.List[RoleGroup]
