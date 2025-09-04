package impl

import (
	"context"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/authorization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
)

func (d drivenImpl) GetAccessorPolicy(ctx context.Context, req *driven.AccessorPolicyArgs) (*driven.AccessorPolicy, error) {
	uri := "/api/authorization/v1/accessor-policy"
	return base.GET[*driven.AccessorPolicy](ctx, d.httpClient, d.path(uri), req)
}

func (d drivenImpl) OperationCheck(ctx context.Context, req *driven.OperationCheckArgs) (*driven.OperationCheckResult, error) {
	uri := "/api/authorization/v1/operation-check"
	return base.POST[*driven.OperationCheckResult](ctx, d.httpClient, d.path(uri), req)
}

func (d drivenImpl) GetResourceOperations(ctx context.Context, req *driven.GetResourceOperationsArgs) ([]*driven.ResourceOperations, error) {
	uri := "/api/authorization/v1/resource-operation"
	return base.POST[[]*driven.ResourceOperations](ctx, d.httpClient, d.path(uri), req)
}

func (d drivenImpl) GetResourceTypeOperations(ctx context.Context, req *driven.GetResourceTypeOperationsArgs) ([]*driven.ResourceOperations, error) {
	uri := "/api/authorization/v1/resource-type-operation"
	return base.POST[[]*driven.ResourceOperations](ctx, d.httpClient, d.path(uri), req)
}
