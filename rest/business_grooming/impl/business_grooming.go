package impl

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/business_grooming"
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

func (d DrivenImpl) GetBusinessFormSource(ctx context.Context, formID string) (res *driven.BusinessFormSourceRes, err error) {
	url := fmt.Sprintf("%s/api/internal/business-grooming/v1/business-model/form/%s/source", d.baseURL, formID)
	resp, err := base.Call[driven.BusinessFormSourceRes](ctx, d.httpClient, http.MethodGet, url, struct{}{})
	if err != nil {
		return nil, err
	}
	return &resp, err
}

const (
	TableKindBusinessNode     = 1 // 业务节点表
	TableKindBusinessStandard = 2 // 业务标准表
	TableKindDataStandard     = 3 // 数据标准表
	TableKindDataMerge        = 4 // 数据融合表
)

func (d DrivenImpl) GetBusinessFormDetails(ctx context.Context, formIDs, tableKinds []string, pageNumber, pageSize int) (res []*driven.BusinessFormDetail, err error) {
	url := fmt.Sprintf("%s/api/internal/business-grooming/v1/business-model/forms?form_ids=%stable_kind=%s&offset=%d&limit=%d", d.baseURL, strings.Join(formIDs, ","), strings.Join(tableKinds, ","), pageNumber, pageSize)
	res, err = base.Call[[]*driven.BusinessFormDetail](ctx, d.httpClient, http.MethodGet, url, struct{}{})
	return
}

func (d DrivenImpl) GetBusinessNodesBrief(ctx context.Context, ids []string) (res []*driven.BusinessNode, err error) {
	url := fmt.Sprintf("%s/api/internal/business-grooming/v1/domain/nodes?id=%s", d.baseURL, strings.Join(ids, ","))
	res, err = base.Call[[]*driven.BusinessNode](ctx, d.httpClient, http.MethodGet, url, struct{}{})
	return
}
