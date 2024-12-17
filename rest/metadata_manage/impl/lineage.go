package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage"
	"encoding/json"
	"net/http"
	"strings"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDrivenImpl 元数据服务的调用
func NewDrivenImpl(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.MetaDataHost,
		httpClient: httpClient,
	}
}

// SendLineage 发送血缘到元数据平台
func (d DrivenImpl) SendLineage(ctx context.Context, data any) error {
	path := "/api/metadata-manage/v1/kafka/produce"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[base.CommonResponse[string]](ctx, d.httpClient, http.MethodPost, url, data)
	if err != nil {
		return err
	}
	return resp.Error()
}

func (d DrivenImpl) QueryLineage(ctx context.Context, req *driven.QueryLineageReqParams) (*driven.QueryLineageResp, error) {
	path := "/api/metadata-manage/v1/queryService/getAdLineage"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[base.CommonResponse[string]](ctx, d.httpClient, http.MethodGet, url, req)
	if err != nil {
		return nil, err
	}
	data := &driven.QueryLineageResp{}
	if err := json.Unmarshal([]byte(resp.Data), &data); err != nil {
		return nil, errorcode.Detail(errorcode.UnmarshalResponseError, err.Error())
	}
	return data, nil
}

func (d DrivenImpl) QueryLineageNode(ctx context.Context, entityType string, id ...string) (*driven.QueryLineageTableResp, error) {
	path := "/api/metadata-manage/v1/queryService/getAdLineage"
	url := d.baseURL + path
	//处理参数
	req := &driven.QueryLineageTableReq{
		EntityType: entityType,
		ID:         strings.Join(id, ","),
	}
	resp, err := base.Call[base.CommonResponse[string]](ctx, d.httpClient, http.MethodGet, url, req)
	if err != nil {
		return nil, err
	}
	data := &driven.QueryLineageTableResp{}
	if err := json.Unmarshal([]byte(resp.Data), &data.Entries); err != nil {
		return nil, errorcode.Detail(errorcode.UnmarshalResponseError, err.Error())
	}
	return data, nil
}
