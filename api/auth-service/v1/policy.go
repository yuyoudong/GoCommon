package v1

// Policy 定义一条权限策略
type Policy struct {
	// 访问者
	Subject
	// 资源
	Object
	// 动作
	Action Action `json:"action,omitempty"`
	// 效果
	PolicyEffect PolicyEffect `json:"policy_effect,omitempty"`
}
