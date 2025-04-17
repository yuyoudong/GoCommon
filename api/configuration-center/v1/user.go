package v1

import meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"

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
