package frontend

import (
	configuration_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/configuration-center/v1"
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1/frontend"
)

// Role 代表角色，及其关联的资源
//
// https://confluence.aishu.cn/x/2w_SDw
type Role struct {
	// 元数据
	meta_v1.MetadataWithOperator
	// 定义
	configuration_center_v1.RoleSpec
	// 关联的权限
	Permissions []configuration_center_v1.Permission `json:"permissions,omitempty"`
}
