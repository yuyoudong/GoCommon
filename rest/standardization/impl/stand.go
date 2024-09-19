package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/standardization"
	"net/http"
	"strings"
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

func (s StandardizationDriven) GetDataElementDetailByCode(ctx context.Context, value ...string) ([]*driven.DataResp, error) {
	return s.getDataElementDetail(ctx, driven.CodeType, value...)
}

func (s StandardizationDriven) GetDataElementDetailByID(ctx context.Context, value ...string) ([]*driven.DataResp, error) {
	return s.getDataElementDetail(ctx, driven.IDType, value...)
}

// getDataElementDetail typeCode default：1，id匹配     2，code匹配
func (s StandardizationDriven) getDataElementDetail(ctx context.Context, typeCode int, value ...string) ([]*driven.DataResp, error) {
	path := "/api/standardization/v1/dataelement/internal/query/list"
	args := driven.GetDataElementDetailReq{
		IDS: strings.Join(value, ","),
	}
	if typeCode == driven.CodeType {
		args = driven.GetDataElementDetailReq{
			Codes: strings.Join(value, ","),
		}
	}
	url := s.baseURL + path
	//处理参数
	resp, err := base.Call[base.CommonResponse[[]*driven.DataResp]](ctx, s.httpClient, http.MethodGet, url, args)
	if err != nil {
		return nil, err
	}
	return resp.Data, err
}
