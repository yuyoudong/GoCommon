package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/indicator_management"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDrivenImpl  指标管理
func NewDrivenImpl(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.IndicatorManagement,
		httpClient: httpClient,
	}
}

func (d DrivenImpl) QueryDomainIndicators(ctx context.Context, flag string, id ...string) (*driven.QueryDomainIndicatorsResp, error) {
	path := "/api/internal/indicator-management/v1/indicator"
	args := driven.QueryDomainIndicatorsArgs{
		Flag: flag,
		ID:   id,
	}
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.QueryDomainIndicatorsResp](ctx, d.httpClient, http.MethodPost, url, args)
	if err != nil {
		return nil, err
	}
	return &resp, err
}

func (d DrivenImpl) QueryDomainIndicatorCountMap(ctx context.Context, flag string, id ...string) (map[string]int64, error) {
	result := make(map[string]int64)
	resp, err := d.QueryDomainIndicators(ctx, flag, id...)
	if err != nil {
		return result, err
	}
	for _, node := range resp.RelationNum {
		result[node.SubjectDomainID] = node.RelationCount
	}
	return result, nil
}
