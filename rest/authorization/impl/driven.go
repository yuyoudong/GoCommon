package impl

import (
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/authorization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"net/http"
)

type drivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewDriven(client *http.Client) driven.Driven {
	return &drivenImpl{
		baseURL:    base.Service.Authorization,
		httpClient: client,
	}
}

func (d drivenImpl) path(uri string) string {
	return d.baseURL + uri
}
