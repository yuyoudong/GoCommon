package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/task_center"
	"fmt"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataViewHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) GetTaskDetailById(ctx context.Context, id string) (res *driven.GetTaskDetailByIdRes, err error) {
	urlStr := fmt.Sprintf("%s/api/task-center/v1/projects/tasks/%s", d.baseURL, id)
	err = base.CallWithToken(ctx, d.httpClient, "task_center Driven GetTaskDetailById", http.MethodGet, urlStr, nil, res)
	if err != nil {
		return nil, err
	}
	return
}
