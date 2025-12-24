package impl

import (
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/authorization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"net/http"
)

type drivenImpl struct {
	privateBaseURL string
	publicBaseURL  string
	httpClient     *http.Client
}

func NewDriven(client *http.Client) driven.Driven {
	return &drivenImpl{
		privateBaseURL: base.Service.AuthorizationPrivateHost,
		publicBaseURL:  base.Service.AuthorizationPublicHost,
		httpClient:     client,
	}
}

func (d drivenImpl) path(uri string) string {
	return d.privateBaseURL + uri
}

func (d drivenImpl) privatePath(uri string) string {
	return d.privateBaseURL + uri
}

func (d drivenImpl) publicPath(uri string) string {
	return d.publicBaseURL + uri
}
