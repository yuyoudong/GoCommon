package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/standardization"
	"net/http"
)

type StandardizationDriven struct {
	baseURL    string
	httpClient *http.Client
}

func NewDriven(httpClient *http.Client) driven.Driven {
	return &StandardizationDriven{
		baseURL:    base.Service.StandardizationHost,
		httpClient: httpClient,
	}
}

func (s StandardizationDriven) GetDataElementDetail(ctx context.Context, typeCode int, value ...string) ([]*driven.DataResp, error) {
	//TODO implement me
	panic("implement me")
}
