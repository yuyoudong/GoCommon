package impl

import (
	"context"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/authorization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
)

func (d drivenImpl) CreateObligationType(ctx context.Context, typeName string, req *driven.ObligationTypeReq) error {
	uri := "/api/authorization/v1/obligation-types/" + typeName
	_, err := base.PUT[any](ctx, d.httpClient, d.privatePath(uri), req)
	return err
}
