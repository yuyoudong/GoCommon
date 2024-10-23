package v1

import (
	"time"

	audit "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	meta "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// AuditEventQuery 定义对 AuditEvent 的查询。
type AuditEventQuery struct {
	// 过滤条件
	Filter *QueryFilter `json:"filter,omitempty"`
	// 排序条件
	Sort QuerySort `json:"sort,omitempty"`
	// 排序方向
	Direction SortDirection `json:"direction,omitempty"`
	// 偏移量，默认为 0。
	Offset int `json:"offset,omitempty"`
	// 期望返回的数量上限，默认为 10。
	Limit int `json:"limit,omitempty"`
}

// QueryFilter 定义过滤审计日志的条件，同时指定多个条件时，过滤同时满足多个条件
// 的审计日志。
type QueryFilter struct {
	// 非空时，过滤指定类型的审计日志
	Type audit.AuditType `json:"type,omitempty"`
	// 非空时，过滤指定级别的审计日志。
	//
	// 指定多个时，过滤任意指定级别的审计日志。
	Levels []audit.Level `json:"levels,omitempty"`
	// 非空时，过滤指定操作类型的审计日志指定多个时。
	//
	// 过滤任意指定操作类型的审计日志。
	Operations []audit.Operation `json:"operations,omitempty"`
	// 非空时，过滤在指定时间段内生成的审计日志
	TimeRange TimeRange `json:"time_range,omitempty"`
	// 非空时，过滤由用户名包含指定字符串的用户产生的审计日志。指定多个用户时，
	//
	// 过滤由用户名包含任意指定字符串的用户产生的审计日志。
	OperatorNames []string `json:"operator_names,omitempty"`
	// 非空时，过滤由用户所属部门完整路径包含指定字符串的用户产生的审计日志。指
	//
	// 定多个用户时，过滤由用户所属部门完整路径包含任意指定字符串的用户产生的审
	// 计日志。
	OperatorDepartments []string `json:"operator_departments,omitempty"`
	// 非空时，过滤用户代理 IP 包含指定字符串的审计日志
	//
	// 指定多个字符串时，过滤用户代理 IP 包含任意指定字符串的审计日志
	OperatorAgentIPs []string `json:"operator_agent_ips,omitempty"`
	// 非空时，过滤描述包含指定字符串的审计日志
	//
	// 指定多个字符串时，过滤描述包含任意指定字符串的审计日志
	Descriptions []string `json:"descriptions,omitempty"`
	// 非空时，过滤详情包含指定字符串的审计日志
	//
	// 指定多个字符串时，过滤详情包含任意指定字符串的审计日志
	Details []string `json:"details,omitempty"`
}

// TimeRange 定义一段时间，闭区间
type TimeRange struct {
	// Unix 时间戳，单位：毫秒。
	//
	// 非空时，不早于指定时间
	Start *meta.TimestampUnixMilli `json:"start,omitempty"`
	// Unix 时间戳，单位：毫秒。
	//
	// 非空时，不晚于指定时间
	End *meta.TimestampUnixMilli `json:"end,omitempty"`
}

// 排序条件
type QuerySort string

const (
	// 根据审计时间发生的时间排序
	QuerySortTimestamp QuerySort = "timestamp"
)

// 排序方向
type SortDirection string

const (
	// 升序
	Ascending SortDirection = "asc"
	// 降序
	Descending SortDirection = "desc"
)

// AuditEventList 定义审计日志列表
type AuditEventList struct {
	// 审计日志列表
	Entries []AuditEvent `json:"entries,omitempty"`
	// 满足过滤条件的审计日志的总数
	TotalCount int `json:"total_count,omitempty"`
}

// AuditEvent 定义一个审计事件，对应一条审计日志。
type AuditEvent struct {
	// 审计日志发生的时间
	Timestamp time.Time `json:"timestamp,omitempty"`
	// 日志级别
	Level audit.Level `json:"level,omitempty"`
	// 操作者的显示名称
	OperatorName string `json:"operator_name,omitempty"`
	// 操作者所属的部门的完整路径列表
	OperatorDepartments []string `json:"operator_departments,omitempty"`
	// 操作者代理的 IP
	OperatorAgentIP string `json:"operator_agent_ip,omitempty"`
	// 操作类型
	Operation audit.Operation `json:"operation,omitempty"`
	// 描述
	Description string `json:"description,omitempty"`
	// 详情，具体定义，每种资源不同
	//  - 接口：DetailAPI
	Detail any `json:"detail,omitempty"`
}

// DetailAPI 定义审计日志：接口详情
type DetailAPI struct {
	// 接口 ID
	ID string `json:"id,omitempty"`
	// 接口名称
	Name string `json:"name,omitempty"`
	// 接口 Owner 的显示名称
	OwnerName string `json:"owner_name,omitempty"`
	// 接口所属主题域的名称路径
	Subject string `json:"subject,omitempty"`
	// 接口所属部门的名称路径
	Department string `json:"department,omitempty"`
}
