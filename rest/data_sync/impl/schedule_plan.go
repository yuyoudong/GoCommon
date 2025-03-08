package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_sync"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"github.com/jinzhu/copier"
)

func (d DrivenImpl) CreateWorkflow(ctx context.Context, id string, plan *driven.WorkflowReq) (err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	args := &driven.WorkflowCreateReq{
		ID: id,
	}
	copier.Copy(args, plan)
	url := d.baseURL + "/api/data-sync/v1/process"
	_, err = base.POST[driven.CsCommonResp[any]](ctx, d.httpClient, url, args)
	return err
}

func (d DrivenImpl) UpdateWorkflow(ctx context.Context, id string, plan *driven.WorkflowReq) (err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	url := d.baseURL + "/api/data-sync/v1/process/" + id
	_, err = base.PUT[driven.CsCommonResp[any]](ctx, d.httpClient, url, plan)
	return err
}

func (d DrivenImpl) DeleteWorkflow(ctx context.Context, id string) (code string, err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	url := d.baseURL + "/api/data-sync/v1/process/" + id
	var resp driven.CsCommonResp[any]
	resp, err = base.DELETE[driven.CsCommonResp[any]](ctx, d.httpClient, url, nil)
	return resp.Code, err
}

func (d DrivenImpl) UpdateWorkflowOnline(ctx context.Context, workflowOnline *driven.WorkflowOnline) (err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	url := d.baseURL + "/api/data-sync/v1/process/cron/online"
	_, err = base.POST[driven.CsCommonResp[any]](ctx, d.httpClient, url, workflowOnline)
	return err
}

func (d DrivenImpl) UpdateWorkflowTimer(ctx context.Context, workflowOnline *driven.WorkflowTimer) (err error) {
	ctx, _ = trace.StartInternalSpan(ctx)
	defer trace.EndSpan(ctx, err)

	url := d.baseURL + "/api/data-sync/v1/process/cron"
	_, err = base.POST[driven.CsCommonResp[any]](ctx, d.httpClient, url, workflowOnline)
	return err
}
