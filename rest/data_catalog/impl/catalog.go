package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_catalog"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewDrivenImpl(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataCatalogHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) QueryCatalogSimple(ctx context.Context, catalogID string) (*driven.QueryCatalogSimpleResp, error) {
	data, err := d.GetDataCatalogDetail(ctx, catalogID)
	if err != nil {
		return nil, err
	}
	return &driven.QueryCatalogSimpleResp{
		CatalogID:    data.ID,
		Title:        data.Name,
		Code:         data.Code,
		ReportStage:  1,
		OrgCode:      data.DepartmentID,
		ResourceType: int32(data.ResourceType),
	}, nil
}

func (d *DrivenImpl) GetDataCatalogDetail(ctx context.Context, catalogID string) (*driven.GetDataCatalogDetailResp, error) {
	const path = "/api/data-catalog/v1/data-catalog/:catalog_id"

	args := &driven.QueryCatalogIDReq{
		CatalogID: catalogID,
	}

	resp, err := base.Call[driven.GetDataCatalogDetailResp](ctx, d.httpClient, http.MethodGet, d.baseURL+path, args)
	if err != nil {
		return nil, err
	}
	resp.ID = catalogID
	return &resp, nil
}

func (d *DrivenImpl) GetDataCatalogColumnList(ctx context.Context, catalogID string) (*driven.GetDataCatalogColumnsRes, error) {
	const path = "/api/data-catalog/v1/data-catalog/:catalog_id/column"

	args := &driven.QueryCatalogIDReq{
		CatalogID: catalogID,
	}

	resp, err := base.Call[driven.GetDataCatalogColumnsRes](ctx, d.httpClient, http.MethodGet, d.baseURL+path, args)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DrivenImpl) GetDataCatalogMountList(ctx context.Context, catalogID string) (*driven.GetDataCatalogMountListRes, error) {
	const path = "/api/data-catalog/v1/data-catalog/:catalog_id/mount"

	args := &driven.QueryCatalogIDReq{
		CatalogID: catalogID,
	}
	resp, err := base.Call[driven.GetDataCatalogMountListRes](ctx, d.httpClient, http.MethodGet, d.baseURL+path, args)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
