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
	// ID
	ServiceID string `json:"service_id,omitempty"`
	// 编码
	ServiceCode string `json:"service_code,omitempty"`
	// 名称
	ServiceName string `json:"service_name,omitempty"`
}
