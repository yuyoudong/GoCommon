package impl

import (
	"context"
	"net/http"
	"net/url"
	"path"

	task_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/task_center/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/task_center"
)

type workOrderTasks struct {
	base   *url.URL
	client *http.Client
}

// Get implements task_center.WorkOrderTaskInterface.
func (c *workOrderTasks) Get(ctx context.Context, id string) (result *task_center_v1.WorkOrderTask, err error) {
	u := *c.base
	u.Path = path.Join(u.Path, id)
	return base.GET[*task_center_v1.WorkOrderTask](ctx, c.client, u.String(), nil)
}

var _ task_center.WorkOrderTaskInterface = &workOrderTasks{}
