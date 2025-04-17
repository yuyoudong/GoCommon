package v1

import (
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// RoleGroup 代表角色组
type RoleGroup struct {
	// 元数据
	meta_v1.Metadata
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
