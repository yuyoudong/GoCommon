package v1

// EnforceRequest 定义一个鉴权请求，auth-service 判断这个请求是否被允许。
type EnforceRequest struct {
	// 操作者
	Subject
	// 资源
	Object
	// 动作
	Action Action `json:"action,omitempty"`
}

type EnforceResponse struct {
	EnforceRequest `json:",inline"`

	Effect PolicyEffect `json:"effect,omitempty"`
}

// PermissionCheckRequest 权限请求参数
type PermissionCheckRequest struct {
	UserID string `json:"user_id"`
	Path   string `json:"path"`
	Method string `json:"method"`
}

// PermissionCheckResponse 权限请求返回结果
type PermissionCheckResponse struct {
	Path           string `json:"path"`
	Method         string `json:"method"`
	Action         string `json:"action"`
	Scope          string `json:"scope"`
	PermissionName string `json:"permission_name"`
	Effect         string `json:"effect"`
}
