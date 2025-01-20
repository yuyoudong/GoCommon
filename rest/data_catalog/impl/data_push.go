package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_catalog"
)

func (d *DrivenImpl) CreateDataPush(ctx context.Context, req *driven.DataPushCreateReq) (string, error) {
	url := d.baseURL + "/api/data-catalog/v1/data-push"
	//处理参数
	resp, err := base.POST[base.IDNameResp](ctx, d.httpClient, url, req)
	if err != nil {
		return "", err
	}
	return resp.ID, err
}

func (d *DrivenImpl) UpdateDataPush(ctx context.Context, req *driven.UpdateReq) (string, error) {
	url := d.baseURL + "/api/data-catalog/v1/data-push"
	//处理参数
	resp, err := base.PUT[base.IDNameResp](ctx, d.httpClient, url, req)
	if err != nil {
		return "", err
	}
	return resp.ID, err
}

func (d *DrivenImpl) History(ctx context.Context, req *driven.TaskExecuteHistoryReq) (*base.PageResult[driven.TaskLogInfo], error) {
	url := d.baseURL + "/api/data-catalog/v1/data-push/schedule/history"
	//处理参数
	resp, err := base.PUT[base.PageResult[driven.TaskLogInfo]](ctx, d.httpClient, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
