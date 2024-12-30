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
		baseURL:    base.Service.BasicBigDataHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) GetLabelByIds(ctx context.Context, ids []string) (*driven.LabelListResp, error) {
	path := "/api/internal/basic-bigdata-service/v1/label/getByIds"
	url := d.baseURL + path
	//处理参数
	arg := struct {
		ID []string `query:"id"`
	}{
		ID: ids,
	}
	resp, err := base.Call[driven.LabelListResp](ctx, d.httpClient, http.MethodGet, url, arg)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
