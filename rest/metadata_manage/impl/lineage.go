package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	metadata_manage "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDriven 元数据服务的调用
func NewDriven(httpClient *http.Client, baseURL string) metadata_manage.Driven {
	return &DrivenImpl{
		baseURL:    baseURL,
		httpClient: httpClient,
	}
}

func (d DrivenImpl) SendLineage(ctx context.Context, data any) error {
	path := "kafka/produce"
	url := d.baseURL + path
	//处理参数
	req := metadata_manage.SendLineageReq{
		SendLineageReqBody: data,
	}
	resp, err := base.Call[base.CommonResponse[string]](ctx, d.httpClient, http.MethodGet, url, req)
	if err != nil {
		return err
	}
	return resp.Error()
}
