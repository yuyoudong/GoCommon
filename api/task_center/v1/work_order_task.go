package v1

import (
	"net/url"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// WorkOrderTask 代表工单任务
//
// TODO: 跳转到华傲的任务详情、异常信息展示、异常信息处理的方式在与华傲对接后再确定
type WorkOrderTask struct {
	// ID，格式 UUID v7
	ID string `json:"id,omitempty"`
	// 创建时间
	CreatedAt meta_v1.Time `json:"created_at,omitempty"`
	// 更新时间
	UpdatedAt meta_v1.Time `json:"updated_at,omitempty"`
	// 名称，最大长度 128
	Name string `json:"name,omitempty"`
	// 所属工单 ID，格式 UUID v7
	WorkOrderID string `json:"work_order_id,omitempty"`
	// 所属部门，最大长度 512。华傲的部门。
	//
	// 适用工单类型：
	//  1. 数据归集
	Department string `json:"department,omitempty"`
	// 执行次数，最大值 4,294,967,295（2^32-1）
	//
	// 适用工单类型：
	//  1. 数据归集
	ExecutionCount int `json:"execution_count,omitempty"`
	// 采集数量，最大值 4,294,967,295（2^32-1）
	//
	// 适用工单类型：
	//  1. 数据归集
	CollectionQuantity int `json:"collection_quantity,omitempty"`
	// 数据源ID
	//
	// 适用工单类型：
	//  1. 数据融合
	DatasourceID string `json:"datasource_id,omitempty"`
	// 数据源， 数据源的名称，最大长度 128
	//
	// 适用工单类型：
	//  1. 数据标准
	//  2、数据融合加工
	Datasource string `json:"datasource,omitempty" form:"max=128"`
	// 标准化数据表，标准化的数据表名称，最大长度 128
	//
	// 适用工单类型：
	//  1. 数据标准
	//  2、数据融合加工
	DataTable string `json:"data_table,omitempty" form:"max=128"`
	// 引用规则，业务标准表的名称，最大长度 128
	//
	// 适用工单类型：
	//  1. 数据标准
	BusinessStandardTable string `json:"business_standard_table,omitempty" form:"max=128"`
	// 状态
	Status WorkOrderTaskStatus `json:"status,omitempty"`
	// 处于当前状态的原因，最大长度 512
	Reason string `json:"reason,omitempty" binding:"max=512"`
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
