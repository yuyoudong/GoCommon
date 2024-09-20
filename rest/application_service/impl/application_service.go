package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/application_service"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"net/http"
)

type Driven struct {
	baseURL string
	client  *http.Client
}

func NewDriven(client *http.Client) application_service.ApplicationServiceDriven {
	return &Driven{baseURL: base.Service.DataApplicationServiceHost, client: client}
}
func (d *Driven) GetServicesDataView(ctx context.Context, serviceId string) (*application_service.GetServicesDataViewRes, error) {
	errorMsg := "ApplicationServiceDriven GetServicesDataView "
	url := d.baseURL + "/api/application-service/frontend/v1/services/" + serviceId + "/data-view"
	res := &application_service.GetServicesDataViewRes{}
	err := base.CallWithTokenNoCode(ctx, d.client, errorMsg, http.MethodGet, url, nil, res)
	if err != nil {
		return res, err
	}
	return res, nil
}
func (d *Driven) GetDataViewServices(ctx context.Context, dataViewId string) (*application_service.GetDataViewServicesRes, error) {
	errorMsg := "ApplicationServiceDriven GetDataViewServices "
	url := d.baseURL + "/api/application-service/frontend/v1/data-view/" + dataViewId + "/services"
	res := &application_service.GetDataViewServicesRes{}
	err := base.CallWithTokenNoCode(ctx, d.client, errorMsg, http.MethodGet, url, nil, res)
	if err != nil {
		return res, err
	}
	return res, nil
}
