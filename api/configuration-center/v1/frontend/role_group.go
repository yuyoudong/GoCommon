package frontend

import (
	configuration_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/configuration-center/v1"
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1/frontend"
)

// RoleGroup 代表角色组及其相关数据
type RoleGroup struct {
	// 元数据
	meta_v1.MetadataWithOperator
	// 定义
	configuration_center_v1.RoleGroupSpec
	// 关联的角色
	Roles []Role `json:"roles,omitempty"`
}
