package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/business_grooming"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewDriven(client *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.BusinessGroomingHost,
		httpClient: client,
	}
}

func (d DrivenImpl) CreateSyncTask(ctx context.Context, req *driven.CollectingModelCreateReq) (*base.IDNameResp, error) {
	path := "/api/business-grooming/v1/collecting/models"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[base.IDNameResp](ctx, d.httpClient, http.MethodPost, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}

func (d DrivenImpl) CreateWorkflow(ctx context.Context, req *driven.WorkflowCreateReq) (*base.IDNameResp, error) {
	path := "/api/business-grooming/v1/workflows"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[base.IDNameResp](ctx, d.httpClient, http.MethodPost, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
