package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_sync"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
)

func (d DrivenImpl) QueryTaskHistory(ctx context.Context, args *driven.TaskLogReq) (*driven.TaskLogDetail, error) {
	var err error
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	url := d.baseURL + "/api/data-sync/v1/model/history"
	resp, err := base.GET[driven.CsCommonResp[*driven.TaskLogDetail]](ctx, d.httpClient, url, args)
	if err != nil {
		return nil, err
	}
	return resp.Data, err
}
