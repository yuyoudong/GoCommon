package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_application_service"
	"fmt"
)

func (d *DrivenImpl) GetSubServiceSimple(ctx context.Context, id string) (*driven.SubService, error) {
	urlStr := d.baseURL + fmt.Sprintf("/api/internal/data-application-service/v1/sub_service/%s", id)
	return base.GET[*driven.SubService](ctx, d.httpClient, urlStr, nil)
}
