package task_center

import (
	"context"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/task_center/v1"
)

type WorkOrderGetter interface {
	WorkOrders() WorkOrderInterface
}

type WorkOrderInterface interface {
	Create(ctx context.Context, workOrder *v1.WorkOrder) (result *v1.WorkOrder, err error)
}
