package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_sync"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
)

func (d DrivenImpl) Run(ctx context.Context, mid string) (err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	args := struct {
		ID string `uri:"id"`
	}{
		ID: mid,
	}
	url := d.baseURL + "/api/data-sync/v1/model/run/:id"
	_, err = base.POST[driven.CsCommonResp[any]](ctx, d.httpClient, url, args)
	return err
}
