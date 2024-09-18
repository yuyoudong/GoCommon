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
	Field ApplicationField `json:"field,omitempty"`
	// 所属部门的 ID
	DepartmentID string `json:"department_id,omitempty"`
	// 所属部门的名称，由服务端设置，不可修改
	DepartmentName string `json:"department_name,omitempty"`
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
	// 审核拒绝意见，由服务端设置。仅当设置了 audit_rejection 参数时，服务端会返
	// 回此字段
	AuditRejection string `json:"audit_rejection,omitempty"`
}

// 应用领域
type ApplicationField struct {
	ID ApplicationFieldID `json:"id,omitempty"`
	// 描述，仅当应用案例为“其他”时有值。
	Description string `json:"description,omitempty"`
}

// 应用领域 ID
type ApplicationFieldID int

const (
	ApplicationFieldID_信用服务 ApplicationFieldID = iota + 1
	ApplicationFieldID_医疗卫生
	ApplicationFieldID_社保就业
	ApplicationFieldID_公共安全
	ApplicationFieldID_城建住房
	ApplicationFieldID_交通运输
	ApplicationFieldID_教育文化
	ApplicationFieldID_科技创新
	ApplicationFieldID_资源能源
	ApplicationFieldID_生态环境
	ApplicationFieldID_工业农业
	ApplicationFieldID_商贸流通
	ApplicationFieldID_财税金融
	ApplicationFieldID_安全生产
	ApplicationFieldID_市场监管
	ApplicationFieldID_社会救助
	ApplicationFieldID_法律服务
	ApplicationFieldID_生活服务
	ApplicationFieldID_气象服务
	ApplicationFieldID_地理空间
	ApplicationFieldID_机构团体
	ApplicationFieldID_其他
)

// 应用案例对某个资源的引用
//
// TODO: 可能在数据资源上报需求完成后重新定义
type ApplicationExampleResourceReference struct {
	Type string `json:"type,omitempty"`
	ID   string `json:"id,omitempty"`
}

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
