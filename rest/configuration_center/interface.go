package configuration_center

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
)

type ConfigurationCenterDriven interface {
	HasAccessPermission(ctx context.Context, uid string, accessType access_control.AccessType, resource access_control.Resource) (bool, error)
	GetRolesInfo(ctx context.Context, rid, uid string) (bool, error)
}
