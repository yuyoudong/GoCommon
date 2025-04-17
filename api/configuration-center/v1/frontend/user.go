package frontend

import (
	configuration_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/configuration-center/v1"
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1/frontend"
)

type User struct {
	// 元数据
	meta_v1.MetadataWithOperator
	// 定义
	configuration_center_v1.UserSpec
	// 用户所属部门路径列表
	ParentDeps []string `json:"parent_deps,omitempty"`
	// 用户所关联的角色列表
	Roles []Role `json:"roles,omitempty"`
	// 用户所关联的权限列表
	Permissions []configuration_center_v1.Permission `json:"permissions,omitempty"`
}
