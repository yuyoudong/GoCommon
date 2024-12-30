package impl

import (
	"context"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/af_sailor"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewSailorDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.AfSailorHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) QueryRecLabelList(ctx context.Context, req *driven.QueryRecommendLabelReq) (*driven.QueryRecommendLabelResp, error) {
	path := "/api/af-sailor/v1/internal/recommend/label"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.QueryRecommendLabelResp](ctx, d.httpClient, http.MethodPost, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
