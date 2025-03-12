package v1

import (
	"net/url"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

// WorkOrderTask 代表工单任务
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
	Department string `json:"department,omitempty"`
	// 执行次数，最大值 4,294,967,295（2^32-1）
	ExecutionCount int `json:"execution_count,omitempty"`
	// 采集数量，最大值 4,294,967,295（2^32-1）
	CollectionQuantity int `json:"collection_quantity,omitempty"`
	// 状态
	Status WorkOrderTaskStatus `json:"status,omitempty"`
}

// WorkOrderTaskStatus 代表工单任务状态
type WorkOrderTaskStatus string

// WorkOrderTaskStatus 代表工单任务状态
const (
	// 已完成
	WorkOrderTaskCompleted WorkOrderTaskStatus = "Completed"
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
