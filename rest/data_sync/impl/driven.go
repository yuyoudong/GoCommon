package impl

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_sync"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDataSyncDriven    数据同步
func NewDataSyncDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataSyncHost,
		httpClient: httpClient,
	}
}
