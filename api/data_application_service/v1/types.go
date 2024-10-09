package v1

// Service 定义接口服务
//
// TODO: 仅包含用到的字段，其他字段用到时再补充
type Service struct {
	ServiceInfo `json:"service_info,omitempty"`
}

// ServiceInfo 定义接口服务的基本信息
//
// TODO: 仅包含用到的字段，其他字段用到时再补充
type ServiceInfo struct {
	ServiceID     string     `json:"service_id,omitempty"`
	ServiceCode   string     `json:"service_code,omitempty"` // 编码
	ServiceName   string     `json:"service_name,omitempty"` // 接口名称
	Department    Department `json:"department"`             // 所属部门
	PublishStatus string     `json:"publish_status"`         // 发布状态
	PublishTime   string     `json:"publish_time"`           // 发布时间
	OnlineStatus  string     `json:"status"`                 // 上线状态
}

type Department struct {
	Id   string `json:"id"`   // 部门ID
	Name string `json:"name"` // 部门名称
}
