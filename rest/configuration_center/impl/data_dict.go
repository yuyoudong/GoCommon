package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"net/http"
)

func (c *ConfigurationCenterDriven) GetDictItemType(ctx context.Context, queryType string, dictTypes ...string) (*driven.GetDictItemTypeResp, error) {
	url := c.baseURL + "/api/internal/configuration-center/v1/dict/get-dict-item-type"
	args := driven.GetDictItemTypeReq{
		DictType:  dictTypes,
		QueryType: queryType,
	}
	//处理参数
	resp, err := base.Call[driven.GetDictItemTypeResp](ctx, c.client, http.MethodGet, url, args)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
