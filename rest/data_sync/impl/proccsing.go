package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_sync"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"github.com/jinzhu/copier"
)

func (d DrivenImpl) CreateProcessingModel(ctx context.Context, id string, model *driven.ProcessModelCUReq) (err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	args := &driven.ProcessModelCreateReq{
		ID: id,
	}
	copier.Copy(args, model)

	url := d.baseURL + "/api/data-sync/v1/compose/model"
	_, err = base.POST[driven.CsCommonResp[any]](ctx, d.httpClient, url, args)
	return err
}

func (d DrivenImpl) UpdateProcessingModel(ctx context.Context, id string, model *driven.ProcessModelCUReq) (err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	url := d.baseURL + "/api/data-sync/v1/compose/model/" + id
	_, err = base.PUT[driven.CsCommonResp[any]](ctx, d.httpClient, url, model)
	return err
}

func (d DrivenImpl) DeleteProcessingModel(ctx context.Context, id string) (code string, err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	url := d.baseURL + "/api/data-sync/v1/compose/model/" + id
	var resp driven.CsCommonResp[any]
	resp, err = base.DELETE[driven.CsCommonResp[any]](ctx, d.httpClient, url, nil)
	return resp.Code, err
}
