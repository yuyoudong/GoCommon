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
