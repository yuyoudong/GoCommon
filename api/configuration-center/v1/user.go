package v1

import (
	"github.com/google/uuid"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// User 代表用户
type User struct {
	// 元数据。已经的删除用户通过 Status 标识，所以 DeletedAt 永远为 nil
	meta_v1.Metadata
	// 定义
	UserSpec
}

// UserSpec 定义一个用户
type UserSpec struct {
	// 显示名称
	//
	// Deprecated: 为避免歧义，请使用 DisplayName
	Name string `json:"name,omitempty"`
	// 显示名称
	DisplayName string `json:"display_name,omitempty"`
	// 登录名称
	LoginName string `json:"login_name,omitempty"`
	// 权限范围
	Scope Scope `json:"scope,omitempty"`
	// 用户类型
	UserType UserType `json:"user_type,omitempty"`
	// 手机号码
	PhoneNumber string `json:"phone_number,omitempty"`
	// 邮箱地址
	MailAddress string `json:"mail_address,omitempty"`
	// 用户状态
	Status UserStatus `json:"status,omitempty"`
}

// 用户类型
type UserType int

const (
	// 用户类型：普通账号
	UserTypeNormal UserType = iota + 1
	// 用户类型：应用账号
	UserTypeAPP
)

// 用户状态
type UserStatus int

const (
	// 用户状态：正常
	UserStatusNormal UserStatus = iota + 1
	// 用户状态：删除
	UserStatusDeleted
)

// UserList 代表用户列表
type UserList meta_v1.List[User]

// UserRoleBinding 代表用户、角色绑定关系
type UserRoleBinding struct {
	// 用户 ID
	UserID uuid.UUID `json:"user_id,omitempty"`
	// 角色 ID
	RoleID uuid.UUID `json:"role_id,omitempty"`
}

// UserRoleBindingProcessing 代表对用户、角色绑定关系的处理
type UserRoleBindingProcessing struct {
	UserRoleBinding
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
	UserPermissionBinding
	// 期望状态
	State meta_v1.ProcessingState `json:"state,omitempty"`
}

// UserRoleGroupBinding 代表用户、角色组绑定关系
type UserRoleGroupBinding struct {
	// 用户 ID
	UserID uuid.UUID `json:"user_id,omitempty"`
	// 角色组 ID
	RoleGroupID uuid.UUID `json:"role_group_id,omitempty"`
}

// UserRoleGroupBindingProcessing 代表对用户、角色组绑定关系的处理
type UserRoleGroupBindingProcessing struct {
	UserRoleGroupBinding
	// 期望状态
	State meta_v1.ProcessingState `json:"state,omitempty"`
}
