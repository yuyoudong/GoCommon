package v1

import "encoding/json"

// Level 定义日志级别
type Level string

const (
	// 信息
	LevelInfo Level = "Info"
	// 警告
	LevelWarn Level = "Warn"
)

// Record 定义一条审计日志记录
type Record struct {
	// 操作描述
	Description string `json:"description,omitempty"`
	// 操作者对象，可以是用户或应用账号
	Operator *Operator `json:"operator,omitempty"`
	// 操作类型
	Operation Operation `json:"operation,omitempty"`
	// 操作对象，必须是一个已存在对象。按此规则，新建操作不应该使用 SourceObject
	// 而是应该使用 TargetObject
	SourceObject json.RawMessage `json:"source_object,omitempty"`
	// 目标对象，SourceObject 对象被操作后的更新结果，例如：重命名业务表将产生一个新的 TargetObject
	TargetObject json.RawMessage `json:"target_object,omitempty"`
}

// Operator 定义了操作者，操作者可以是用户或应用账号
type Operator struct {
	// 操作者类型
	Type OperatorType `json:"type,omitempty"`
	// 操作者 ID
	ID string `json:"id,omitempty"`
	// 操作者名称，如果是用户则显示为用户名
	Name string `json:"name,omitempty"`
	// 用户所属部门，仅当 Type 为 OperatorAuthenticatedUser 时需要
	Department []Department `json:"department,omitempty"`
	// 用户代理，仅当 Type 为 OperatorAuthenticatedUser 时需要
	Agent *Agent `json:"agent,omitempty"`
}

// OperatorType 定义操作者的类型，当前仅支持 OperatorAuthenticatedUser
type OperatorType string

// Department 定义用户所属的部门
type Department struct {
	// 用户所属部门 ID 全路径
	ID string `json:"id,omitempty"`
	// 用户所属部门名称全路径
	Name string `json:"name,omitempty"`
}

// Agent 定义用户代理
type Agent struct {
	// 客户端类型
	Type AgentType `json:"type,omitempty"`
	// 客户端 IP 地址
	IP string `json:"ip,omitempty"`
	// 客户端 IP 地址和中间代理
	IPs []string `json:"ips,omitempty"`
}

// AgentType 定义客户端类型
type AgentType string

// Operation 定义了可唯一标识的操作动作
type Operation string

// ResourceObject 定义了被操作的资源对象
type ResourceObject interface {
	// GetName 返回资源的名称
	GetName() string
}
