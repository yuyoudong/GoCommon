package v1

import (
	"net/url"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// WorkOrderTask 代表工单任务
type WorkOrderTask struct {
	// ID，格式 UUID v7
	ID string `json:"id,omitempty"`
	// 第三方平台的 ID
	ThirdPartyID string `json:"third_party_id,omitempty"`
	// 创建时间
	CreatedAt meta_v1.Time `json:"created_at,omitempty"`
	// 更新时间
	UpdatedAt meta_v1.Time `json:"updated_at,omitempty"`
	// 名称，最大长度 128
	Name string `json:"name,omitempty"`
	// 所属工单 ID，格式 UUID v7
	WorkOrderID string `json:"work_order_id,omitempty"`
	// 工单任务状态
	Status WorkOrderTaskStatus `json:"status,omitempty"`
	// 任务处于当前状态的原因，比如失败原因
	Reason string `json:"reason,omitempty"`
	// 任务失败处理 URL
	Link string `json:"link,omitempty"`

	// 根据工单类型对应不同任务详情
	WorkOrderTaskTypedDetail
}

// WorkOrderTaskTypedDetail 代表各种类型工单的任务详情
//
// 有且只有一个字段有值
type WorkOrderTaskTypedDetail struct {
	// 数据归集工单的任务详情
	DataAggregationInventory *WorkOrderTaskDetailAggregationInventoryDetail `json:"data_aggregation_inventory,omitempty"`
	// 数据理解工单的任务详情
	DataComprehension *WorkOrderTaskDetailComprehensionDetail `json:"data_comprehension,omitempty"`
	// 数据融合工单的任务详情
	DataFusion *WorkOrderTaskDetailFusionDetail `json:"data_fusion,omitempty"`
	// 数据质量工单的任务详情
	DataQuality *WorkOrderTaskDetailQualityDetail `json:"data_quality,omitempty"`
	// 数据质量稽查工单的任务详情
	DataQualityAudit []*WorkOrderTaskDetailQualityAuditDetail `json:"data_quality_audit,omitempty"`
}

// 数据归集工单的任务详情
type WorkOrderTaskDetailAggregationInventoryDetail struct {
	// 部门 ID
	DepartmentID string `json:"department_id,omitempty"`
	// 部门路径，如果可以根据部门 iD 查询路径，创建、更新任务时可以不需要这个字段
	DepartmentPath string `json:"department_path,omitempty"`
	// 目标表 ID
	TargetID string `json:"target_id,omitempty"`
	// 目标表名称，如果可以根据目标表 ID 查询名称，创建、更新任务时可以不需要这个字段
	TargetName string `json:"target_name,omitempty"`
	// 归集数量，代表这个任务中归集的数据的数量
	Count int `json:"count,omitempty"`
}

// 数据理解工单的任务详情
type WorkOrderTaskDetailComprehensionDetail struct{}

// 数据融合工单的任务详情
type WorkOrderTaskDetailFusionDetail struct {
	// 数据源 ID
	DatasourceID string `json:"datasource_id,omitempty"`
	// 数据源名称
	DatasourceName string `json:"datasource_name,omitempty"`
	// 数据表名称
	DataTable string `json:"data_table,omitempty"`
}

// 数据质量工单的任务详情
type WorkOrderTaskDetailQualityDetail struct{}

// 数据质量稽查工单的任务详情
type WorkOrderTaskDetailQualityAuditDetail struct {
	// ID，格式 UUID v7
	ID string `json:"id,omitempty"`
	// 所属工单 ID，格式 UUID v7
	WorkOrderID string `json:"work_order_id,omitempty"`
	// 数据源 ID
	DatasourceID string `json:"datasource_id,omitempty"`
	// 数据源名称
	DatasourceName string `json:"datasource_name,omitempty"`
	// 数据表名称
	DataTable string `json:"data_table,omitempty"`
	// 检测方案
	DetectionScheme string `json:"detection_scheme,omitempty"`
	// 工单任务状态
	Status WorkOrderTaskStatus `json:"status,omitempty"`
	// 任务处于当前状态的原因，比如失败原因
	Reason string `json:"reason,omitempty"`
	// 任务失败处理 URL
	Link string `json:"link,omitempty"`
}

// WorkOrderTaskStatus 代表工单任务状态
type WorkOrderTaskStatus string

// WorkOrderTaskStatus 代表工单任务状态
const (
	// 进行中
	WorkOrderTaskRunning WorkOrderTaskStatus = "Running"
	// 已完成
	WorkOrderTaskCompleted WorkOrderTaskStatus = "Completed"
	// 异常
	WorkOrderTaskFailed WorkOrderTaskStatus = "Failed"
)

// WorkOrderTaskList 代表工单任务列表
type WorkOrderTaskList meta_v1.List[WorkOrderTask]

// WorkOrderTaskListOptions 代表获取工单任务的选项
type WorkOrderTaskListOptions struct {
	meta_v1.ListOptions

	// 工单 ID。非空时，返回属于这个工单的任务。
	WorkOrderID string `json:"work_order_id,omitempty" form:"work_order_id"`
}

func (opts *WorkOrderTaskListOptions) UnmarshalQuery(data url.Values) (err error) {
	if err = opts.ListOptions.UnmarshalQuery(data); err != nil {
		return
	}
	for k, values := range data {
		for _, v := range values {
			switch k {
			case "work_order_id":
				opts.WorkOrderID = v
			default:
				continue
			}
		}
	}
	return nil
}
