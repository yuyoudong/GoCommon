package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"net/http"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_application_service"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDrivenImpl  指标管理
func NewDrivenImpl(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataApplicationServiceHost,
		httpClient: httpClient,
	}
}

func (d DrivenImpl) QueryDomainServices(ctx context.Context, flag string, isOperator bool, id ...string) (*driven.QueryDomainServicesResp, error) {
	path := "/api/data-application-service/internal/v1/stats/subject-relation-count"
	args := driven.QueryDomainServicesArgs{
		Flag:       flag,
		IsOperator: isOperator,
		ID:         id,
	}
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.QueryDomainServicesResp](ctx, d.httpClient, http.MethodPost, url, args)
	if err != nil {
		return nil, err
	}
	return &resp, err
}

func (d DrivenImpl) QueryDomainApplicationServiceCountMap(ctx context.Context, flag string, isOperator bool, id ...string) (map[string]int64, error) {
	result := make(map[string]int64)
	resp, err := d.QueryDomainServices(ctx, flag, isOperator, id...)
	if err != nil {
		return result, err
	}
	for _, node := range resp.RelationNum {
		if node.RelationServiceNum <= 0 {
			continue
		}
		result[node.SubjectDomainID] = node.RelationServiceNum
	}
	return result, nil
}
func (d *DrivenImpl) GetServicesDataView(ctx context.Context, serviceId string) (*driven.GetServicesDataViewRes, error) {
	errorMsg := "ApplicationServiceDriven GetServicesDataView "
	url := d.baseURL + "/api/data-application-service/frontend/v1/services/" + serviceId + "/data-view"
	res := &driven.GetServicesDataViewRes{}
	log.Infof(errorMsg+" url:%s \n ", url)
	err := base.CallWithTokenNoCode(ctx, d.httpClient, errorMsg, http.MethodGet, url, nil, res)
	if err != nil {
		return res, err
	}
	return res, nil
}
func (d *DrivenImpl) GetDataViewServices(ctx context.Context, dataViewId string) (*driven.GetDataViewServicesRes, error) {
	errorMsg := "ApplicationServiceDriven GetDataViewServices "
	url := d.baseURL + "/api/data-application-service/frontend/v1/data-view/" + dataViewId + "/services"
	res := &driven.GetDataViewServicesRes{}
	log.Infof(errorMsg+" url:%s \n ", url)
	err := base.CallWithTokenNoCode(ctx, d.httpClient, errorMsg, http.MethodGet, url, nil, res)
	if err != nil {
		return res, err
	}
	return res, nil
}
