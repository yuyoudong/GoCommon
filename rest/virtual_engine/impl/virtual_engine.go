package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/virtual_engine"
	"net/http"
	"strings"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewDrivenImpl(client *http.Client) virtual_engine.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.VirtualEngineHost,
		httpClient: client,
	}
}

func (d DrivenImpl) DatabaseTypeMapping(ctx context.Context, req *virtual_engine.DatabaseTypeMappingReq) (*virtual_engine.DatabaseTypeMappingResp, error) {
	path := "/api/virtual_engine_service/v1/connectors/type/mapping"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[virtual_engine.DatabaseTypeMappingResp](ctx, d.httpClient, http.MethodPost, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}

func (d DrivenImpl) queryTableDetail(ctx context.Context, catalog, schema, table string) ([]virtual_engine.TableWithFieldsResp, error) {
	path := "/api/virtual_engine_service/v1/metadata/columns/" + catalog + "/" + strings.ToLower(schema) + "/" + table
	url0 := d.baseURL + path
	resp, err := base.Call[[]virtual_engine.TableWithFieldsResp](ctx, d.httpClient, http.MethodPost, url0, nil)
	if err != nil {
		return nil, err
	}
	return resp, err
}

func (d DrivenImpl) TableFieldsDetail(ctx context.Context, catalog, schema, table string) ([]virtual_engine.DataTableFieldResp, error) {
	details, err := d.queryTableDetail(ctx, catalog, schema, table)
	if err != nil {
		return nil, err
	}
	res := make([]virtual_engine.DataTableFieldResp, 0)
	for _, field := range details {
		length, precision := parsePrecision(field.OrigType)
		res = append(res, virtual_engine.DataTableFieldResp{
			Name:           field.Name,
			Type:           field.Type,
			Description:    field.Description,
			RawType:        field.TypeSignature.RawType,
			OrigType:       field.OrigType,
			Length:         length,
			FieldPrecision: precision,
		})
	}
	return res, err
}

func (d DrivenImpl) DBConnectorConfig(ctx context.Context, connector string) (*virtual_engine.ConnectorConfigResp, error) {
	path := "/api/virtual_engine_service/v1/connectors/config/" + connector
	url0 := d.baseURL + path
	resp, err := base.GET[virtual_engine.ConnectorConfigResp](ctx, d.httpClient, url0, nil)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
