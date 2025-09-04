package impl

import (
	"context"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/authorization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
)

func (d drivenImpl) GetRole(ctx context.Context, id string) (*driven.RoleDetail, error) {
	uri := "/api/authorization/v1/roles/" + id
	return base.GET[*driven.RoleDetail](ctx, d.httpClient, d.path(uri), nil)
}

func (d drivenImpl) ListRoles(ctx context.Context, req *driven.RoleListArgs) (*base.PageResult[driven.RoleDetail], error) {
	uri := "/api/authorization/v1/roles"
	return base.GET[*base.PageResult[driven.RoleDetail]](ctx, d.httpClient, d.path(uri), req)
}

func (d drivenImpl) ListRoleMembers(ctx context.Context, req *driven.RoleMemberArgs) (*base.PageResult[driven.MemberInfo], error) {
	uri := "/api/authorization/v1/role-members/:id"
	return base.GET[*base.PageResult[driven.MemberInfo]](ctx, d.httpClient, d.path(uri), req)
}

func (d drivenImpl) UpdateRoleMembers(ctx context.Context, req *driven.UpdateRoleMemberArgs) error {
	uri := "/api/authorization/v1/role-members/:id"
	_, err := base.POST[any](ctx, d.httpClient, d.path(uri), req)
	return err
}
