package application_service

import "context"

type ApplicationServiceDriven interface {
	GetServicesDataView(ctx context.Context, serviceId string) (*GetServicesDataViewRes, error)  //接口关联的视图
	GetDataViewServices(ctx context.Context, dataViewId string) (*GetDataViewServicesRes, error) //视图关联的接口
}

type ArrayResult[T any] struct {
	Entries []*T `json:"entries" binding:"omitempty"` // 对象列表
}

//region GetServicesDataView

type GetServicesDataViewRes struct {
	DataViewId string `json:"data_view_id"`
	ArrayResult[ServicesGetByDataViewId]
}

//endregion
//region GetDataViewServices

type GetDataViewServicesRes struct {
	ArrayResult[ServicesGetByDataViewId]
}

type ServicesGetByDataViewId struct {
	ServiceID   string `json:"service_id"`   // 接口ID
	ServiceCode string `json:"service_code"` // 接口编码
	ServiceName string `json:"service_name"` // 接口名称
}

//endregion
