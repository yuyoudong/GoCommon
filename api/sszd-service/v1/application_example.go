package v1

import (
	"time"

	meta "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// 应用案例列表
type ApplicationExampleList meta.List[ApplicationExample]

// 应用案例
type ApplicationExample struct {
	// ID，创建时不需要指定
	ID string `json:"id,omitempty"`
	// 应用案例在省平台的 ID，只有本地创建并上报到省平台，或从省平台同步的应用案
	// 例的此字段非空
	IDInProvince string `json:"id_in_province,omitempty"`
	// 名称
	Name string `json:"name,omitempty"`
	// 描述
	Description string `json:"description,omitempty"`
	// 所属应用领域
	FieldType string `json:"field,omitempty"`
	// 其他所属领域，当所属领域填写 99 时必填
	FieldDescription string `json:"field_description,omitempty"`
	// 所属应用的 ID
	ApplicationID string `json:"application_id,omitempty"`
	// 所属应用的名称，由服务端设置，不可修改
	ApplicationName string `json:"application_name,omitempty"`
	// 所属部门的 ID
	DepartmentID string `json:"department_id,omitempty"`
	// 所属部门的名称，由服务端设置，不可修改
	//
	// Deprecated: Use DepartmentPath instead.
	DepartmentName string `json:"department_name,omitempty"`
	// 所属部门及其上级部门的路径，由服务端设置，不可修改
	DepartmentPath string `json:"department_path,omitempty"`
	// 业务事项（业务流程）的 ID
	ProcessID string `json:"process_id,omitempty"`
	// 业务事项的名称，由服务端设置，不可修改
	ProcessName string `json:"process_name,omitempty"`
	// 属于应用案例的资源列表
	Resources []ApplicationExampleResourceReference `json:"resources,omitempty"`
	// 创建者的 ID。同一个创建者不能创建相同名称的应用案例。不同创建者可以创建相
	// 同名称的应用案例。
	CreatorID string `json:"creator_id,omitempty"`
	// 来源，由服务端设置，不可修改
	Source ApplicationExampleSource `json:"source,omitempty"`
	// 状态，由服务端设置，不可修改。只有本地创建的应用案例此字段才有值
	Status ApplicationExampleStatus `json:"status,omitempty"`
	// 创建时间
	CreationTimestamp time.Time `json:"creation_timestamp,omitempty"`
	// 审核拒绝意见，由服务端设置
	AuditRejection string `json:"audit_rejection,omitempty"`
}

// 应用案例对某个资源的引用
type ApplicationExampleResourceReference struct {
	// 资源类型
	Type ApplicationExampleResourceType `json:"type,omitempty"`
	// 资源 ID
	ID string `json:"id,omitempty"`
	// 资源名称
	Name string `json:"name,omitempty"`
	// 资源描述
	Description string `json:"description,omitempty"`
	// 数据资源所属数据资源目录的名称
	CatalogName string `json:"catalog_name,omitempty"`
	// 资源所属部门及其上级部门的完整路径
	DepartmentPath string `json:"department_path,omitempty"`
}

// 应用案例所引用资源的类型
type ApplicationExampleResourceType string

const (
	// 接口
	ApplicationExampleResourceAPI ApplicationExampleResourceType = "API"
	// 数据库
	ApplicationExampleResourceDB ApplicationExampleResourceType = "DB"
	// 文件
	ApplicationExampleResourceFile ApplicationExampleResourceType = "File"
)

// 应用案例的来源
type ApplicationExampleSource string

const (
	// 本地，应用案例在本地即市平台创建
	ApplicationLocal ApplicationExampleSource = "Local"
	// 省平台，应用案例同步自省平台
	ApplicationProvince ApplicationExampleSource = "Province"
)

// 应用案例的状态
type ApplicationExampleStatus string

const (
	// 上报审核中
	ApplicationReportAuditing ApplicationExampleStatus = "ReportAuditing"
	// 上报已驳回
	ApplicationReportRejected ApplicationExampleStatus = "ReportRejected"
	// 已撤销上报
	ApplicationReportUndone ApplicationExampleStatus = "ReportUndone"
	// 上报失败
	ApplicationReportFailed ApplicationExampleStatus = "ReportFailed"
	// 已上报
	ApplicationReported ApplicationExampleStatus = "Reported"
	// 下架审核中
	ApplicationWithdrawAuditing ApplicationExampleStatus = "WithdrawAuditing"
	// 下架已驳回
	ApplicationWithdrawRejected ApplicationExampleStatus = "WithdrawRejected"
	// 未上报
	ApplicationUnreported ApplicationExampleStatus = "Unreported"
)

// 删除应用案例的选项
type ApplicationExampleDeleteOptions struct {
	// 从指定源删除应用案例
	//  local：从本地删除应用案例，在省平台存在的应用案例不能从本地删除。如果应用案例是从本地上报到省平台的，则需要先从省平台删除，才可以从本地删
	//  province：从省平台删除应用案例。只有本地上报到省平台的应用案例，可以从省平台删除。从省平台删除后，本地依然存在。
	Source ApplicationExampleSource `json:"source,omitempty"`
}

// 获取应用案例列表的选项
type ApplicationExampleListOptions struct {
	meta.ListOptions
	// 返回指定来源的应用案例
	Source ApplicationExampleSource `json:"source,omitempty" form:"source"`
	// 非空时，过滤名称包含指定值的应用案例，模糊匹配
	Name string `json:"name,omitempty" form:"name"`
	// 非空时，过滤指定状态的应用案例
	Status ApplicationExampleStatus `json:"status,omitempty" form:"status"`
	// 非空时，过滤属于指定部门及其子部门的应用案例
	DepartmentID string `json:"department_id,omitempty" form:"department_id"`
}
