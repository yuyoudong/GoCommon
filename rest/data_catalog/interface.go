package data_catalog

import "context"

type Driven interface {
	QueryCatalogSimple(ctx context.Context, catalogID string) (*QueryCatalogSimpleResp, error)
	QueryCatalogDetail(ctx context.Context, catalogID string) (*QueryCatalogDetailResp, error)
	QueryCatalogByPage(ctx context.Context, req *QueryCatalogByPageReq) (*QueryCatalogByPageResp, error)
	QueryCatalogColumns(ctx context.Context, catalogID string) (*QueryCatalogColumnsResp, error)
	QueryCatalogMount(ctx context.Context, catalogID string) (*QueryCatalogMountResp, error)
}

type QueryCatalogIDReq struct {
	CatalogID string `uri:"catalog_id"`
}

type QueryCatalogSimpleResp struct {
	CatalogID    string `json:"catalog_id"`
	Title        string `json:"title"`
	Code         string `json:"code"`
	ReportStage  int    `json:"report_stage"`
	OrgCode      string `json:"org_code"`
	ResourceType int32  `json:"resource_type"`
}

type QueryCatalogDetailResp struct {
	CatalogID    string `json:"catalog_id"`
	Title        string `json:"title"`
	Code         string `json:"code"`
	ReportStage  int    `json:"report_stage"`
	OrgCode      string `json:"org_code"`
	ResourceType int32  `json:"resource_type"`
}

type QueryCatalogByPageReq struct {
	Offset    *int    `query:"offset"`    // 页码，默认1
	Limit     *int    `query:"limit"`     // 每页大小，默认10 limit=0不分页
	Direction *string `query:"direction"` // 排序方向，枚举：asc：正序；desc：倒序。默认倒序
	Sort      *string `query:"sort"`      // 排序类型，枚举：created_at：按创建时间排序；updated_at：按更新时间排序。默认按创建时间排序
}

type QueryCatalogByPageResp struct{}

type QueryCatalogColumnsResp struct{}

type QueryCatalogMountResp struct{}
