package configuration_center

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
)

type ConfigurationCenterDriven interface {
	HasAccessPermission(ctx context.Context, uid string, accessType access_control.AccessType, resource access_control.Resource) (bool, error)
	GetRolesInfo(ctx context.Context, rid, uid string) (bool, error)
	GetInfoSystemsPrecision(ctx context.Context, ids []string) ([]*GetInfoSystemByIdsRes, error)
	GetDataSourcePrecision(ctx context.Context, ids []string) ([]*GetDataSourcesByIds, error)
	GetDataSourcesByType(ctx context.Context, dataBaseType string) ([]*DataSourcePage, error)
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

type GetDataSourcesByIds struct {
	DataSourceID   uint64 `json:"data_source_id"`   // 数据源雪花id
	ID             string `json:"id"`               // 数据源业务id
	InfoSystemID   string `json:"info_system_id"`   // 信息系统id
	Name           string `json:"name"`             // 数据源名称
	CatalogName    string `json:"catalog_name"`     // 数据源catalog名称
	Type           int32  `json:"type"`             // 数据库类型
	Host           string `json:"host"`             // 连接地址
	Port           int32  `json:"port"`             // 端口
	Username       string `json:"username"`         // 用户名
	DatabaseName   string `json:"database_name"`    // 数据库名称
	Schema         string `json:"schema"`           // 数据库模式
	SourceType     int32  `json:"source_type"`      // 数据源类型 1:记录型、2:分析型
	CreatedByUID   string `json:"created_by_uid"`   // 创建人id
	CreatedAt      int64  `json:"created_at"`       // 创建时间
	UpdatedByUID   string `json:"updated_by_uid"`   // 更新人id
	UpdatedAt      int64  `json:"updated_at"`       // 更新时间
	LastScan       int64  `json:"last_scan"`        // 最近一次扫描时间
	DataViewSource string `json:"data_view_source"` // 数据视图源
}

type DataSourcePage struct {
	ID           string `json:"id"`             // 数据源id
	Name         string `json:"name"`           // 数据源名称
	CatalogName  string `json:"catalog_name"`   // 数据源catalog名称
	Type         string `json:"type"`           // 数据源类型
	SourceType   string `json:"source_type"`    // 数据源来源类型
	DatabaseName string `json:"database_name"`  // 数据库名称
	Schema       string `json:"schema"`         // 数据库模式
	UpdatedByUID string `json:"updated_by_uid"` // 修改人
	UpdatedAt    int64  `json:"updated_at"`     // 修改时间
}
