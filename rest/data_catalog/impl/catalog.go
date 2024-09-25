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
	//TODO implement me
	panic("implement me")
}

func (d *DrivenImpl) QueryCatalogDetail(ctx context.Context, catalogID string) (*driven.QueryCatalogDetailResp, error) {
	const path = "/api/data-catalog/v1/data-catalog/:catalog_id"

	args := &driven.QueryCatalogIDReq{
		CatalogID: catalogID,
	}

	resp, err := base.Call[driven.QueryCatalogDetailResp](ctx, d.httpClient, http.MethodGet, d.baseURL+path, args)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DrivenImpl) QueryCatalogByPage(ctx context.Context, req *driven.QueryCatalogByPageReq) (*driven.QueryCatalogByPageResp, error) {
	//TODO implement me
	panic("implement me")
}

func (d *DrivenImpl) QueryCatalogColumns(ctx context.Context, catalogID string) (*driven.QueryCatalogColumnsResp, error) {
	const path = "/api/data-catalog/v1/data-catalog/:catalog_id/column"

	args := &driven.QueryCatalogIDReq{
		CatalogID: catalogID,
	}

	resp, err := base.Call[driven.QueryCatalogColumnsResp](ctx, d.httpClient, http.MethodGet, d.baseURL+path, args)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DrivenImpl) QueryCatalogMount(ctx context.Context, catalogID string) (*driven.QueryCatalogMountResp, error) {
	const path = "/api/data-catalog/v1/data-catalog/:catalog_id/mount"

	args := &driven.QueryCatalogIDReq{
		CatalogID: catalogID,
	}

	resp, err := base.Call[driven.QueryCatalogMountResp](ctx, d.httpClient, http.MethodGet, d.baseURL+path, args)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
