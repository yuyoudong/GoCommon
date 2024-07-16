package v1

// EnforceRequest 定义一个鉴权请求，auth-service 判断这个请求是否被允许。
type EnforceRequest struct {
	// 操作者
	Subject Subject `json:",inline"`
	// 资源
	Object Object `json:",inline"`
	// 动作
	Action Action `json:"action,omitempty"`
}

type EnforceResponse struct {
	EnforceRequest `json:",inline"`

	Effect PolicyEffect `json:"effect,omitempty"`
}
