package v1

import (
	"time"

	meta "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// 应用案例审核
type ApplicationExampleAudit struct {
	// ID，对应 workflow 的 proc_inst_id
	ID string `json:"id,omitempty"`
	// 类型
	Type ApplicationExampleAuditType `json:"type,omitempty"`
	// 被审核的应用案例。因为是引用所以使用指针
	ApplicationExample *ApplicationExample `json:"application_example,omitempty"`
	// 状态
	Status ApplicationExampleAuditStatus `json:"status,omitempty"`
	// 创建时间
	CreationTimestamp time.Time `json:"creation_timestamp,omitempty"`
}

// 应用案例审核列表
type ApplicationExampleAuditList meta.List[ApplicationExampleAudit]

// 应用案例审核类型
type ApplicationExampleAuditType string

// 应用案例审核状态
const (
	// 上报
	ApplicationExampleAuditTypeReport ApplicationExampleAuditType = "Report"
	// 下架
	ApplicationExampleAuditTypeWithdraw ApplicationExampleAuditType = "Withdraw"
)

// 应用案例审核状态
type ApplicationExampleAuditStatus string

const (
	// 待上报
	Pending ApplicationExampleAuditStatus = "Pending"
	// 审核中
	Auditing ApplicationExampleAuditStatus = "Auditing"
	// 已通过
	Approved ApplicationExampleAuditStatus = "Approved"
	// 已拒绝
	Rejected ApplicationExampleAuditStatus = "Rejected"
	// 已撤销
	Undone ApplicationExampleAuditStatus = "Undone"
)

// 获取应用案例审核列表的选项
type ApplicationExampleAuditListOptions struct {
	meta.ListOptions
	// 非空时，返回指定类型的应用案例审核
	Type ApplicationExampleAuditType `json:"type,omitempty" form:"type"`
	// 非空时，返回指定状态的应哟给你案例审核
	//
	// 因为进一步需要解析逗号分隔的字符串所以不使用 form tag 直接解析 query
	Statuses []ApplicationExampleAuditStatus `json:"statuses,omitempty"`
}
