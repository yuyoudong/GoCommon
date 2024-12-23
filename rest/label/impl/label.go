package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/label"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewBigDataDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataViewHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) QueryRecLabelList(ctx context.Context, req *driven.QueryRecommendLabelReq) (*driven.QueryRecommendLabelResp, error) {
	path := "/api/internal/af-sailor/v1/recommend/label"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.QueryRecommendLabelResp](ctx, d.httpClient, http.MethodPost, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
