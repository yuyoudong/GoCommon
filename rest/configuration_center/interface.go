package configuration_center

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
)

type ConfigurationCenterDriven interface {
	HasAccessPermission(ctx context.Context, uid string, accessType access_control.AccessType, resource access_control.Resource) (bool, error)
	GetRolesInfo(ctx context.Context, rid, uid string) (bool, error)
	GetInfoSystemsPrecision(ctx context.Context, ids []string) ([]*GetInfoSystemByIdsRes, error)
}

type GetInfoSystemByIdsRes struct {
	ID           string `json:"id"`             // 信息系统业务id
	Name         string `json:"name"`           // 信息系统名称
	Description  string `json:"description"`    // 信息系统描述
	CreatedAt    int64  `json:"created_at"`     // 创建时间
	CreatedByUID string `json:"created_by_uid"` // 创建用户ID
	UpdatedAt    int64  `json:"updated_at"`     // 更新时间
	UpdatedByUID string `json:"updated_by_uid"` // 更新用户ID
}
