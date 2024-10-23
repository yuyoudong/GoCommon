package configuration_center

import (
	"context"
	"time"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
)

type Driven interface {
	HasAccessPermission(ctx context.Context, uid string, accessType access_control.AccessType, resource access_control.Resource) (bool, error)
	GetRolesInfo(ctx context.Context, rid, uid string) (bool, error)
	HasRoles(ctx context.Context, roles ...string) (bool, error)
	GetInfoSystemsPrecision(ctx context.Context, ids []string) ([]*GetInfoSystemByIdsRes, error)
	GetDataSourcePrecision(ctx context.Context, ids []string) ([]*DataSourcesPrecision, error)
	GetDataSourcesByType(ctx context.Context, dataBaseType string) ([]*DataSourcePage, error)
	GetAllDataSources(ctx context.Context) ([]*DataSources, error)
	GetDepartments(ctx context.Context, orgCodes []string) ([]*DepartmentInternal, error)  //获取部门列表，省市直达用，其他服务慎用
	GetDepartmentsByCode(ctx context.Context, orgCode string) (*DepartmentInternal, error) //获取部门列表，省市直达用，其他服务慎用
	GetDepartmentList(ctx context.Context, reqParam QueryPageReqParam) (res *QueryPageReapParam, err error)
	GetDepartmentPrecision(ctx context.Context, ids []string) (res *GetDepartmentPrecisionRes, err error)
	GetDepartmentByPath(ctx context.Context, paths *GetDepartmentByPathReq) (res *GetDepartmentByPathRes, err error)
	QueryDataGrade(ctx context.Context, id ...string) (map[string]*HierarchyTag, error)
	GetLabelById(ctx context.Context, id string) (*GetLabelByIdRes, error)
	GetLabelByIds(ctx context.Context, ids string) (*GetLabelByIdsRes, error)
	GetLabelByName(ctx context.Context, name string) (*GetLabelByIdRes, error)
	GetProcessBindByAuditType(ctx context.Context, auditType *GetProcessBindByAuditTypeReq) (res *GetProcessBindByAuditTypeRes, err error)
	DeleteProcessBindByAuditType(ctx context.Context, auditType *DeleteProcessBindByAuditTypeReq) (err error)
	GetThirdPartyAddr(ctx context.Context, name string) ([]*GetThirdPartyAddressRes, error)
	GetUser(ctx context.Context, id string, opts GetUserOptions) (*User, error)
	HasAppsAccessPermission(ctx context.Context, uid string, resource string) (bool, error)
	GetAppsByAccountId(ctx context.Context, id string) (*Apps, error)
	GetUsingType(ctx context.Context) (int, error)
	//UsersRoles 返回当前用户拥有的角色列表
	UsersRoles(ctx context.Context) ([]Role, error)
	HasAccessPermissionApps(ctx context.Context) (*AppList, error)
	// GetRoleIDs 返回指定用户所拥有角色的 ID 列表，如果未指定用户则返回所有角色
	GetRoleIDs(ctx context.Context, userID string) ([]string, error)
	// 获取应用
	GetApplication(ctx context.Context, id string) (*Apps, error)
	// 获取应用列表，指定应用开发者
	ListApplicationsByDeveloperID(ctx context.Context, id string) ([]Application, error)
	Generate(ctx context.Context, id string, count int) (*CodeList, error)
	//GlobalConfig 全局通用配置
	GlobalConfig
}

type GlobalConfig interface {
	// GetGlobalConfig  获取配置中心全局配置通用接口
	GetGlobalConfig(ctx context.Context, key string) (string, error)
	GetGlobalSwitch(ctx context.Context, key string) (bool, error)
	// PutGlobalConfig  修改配置中心全局配置通用接口
	PutGlobalConfig(ctx context.Context, key, value string) error
}

type GetInfoSystemByIdsRes struct {
	ID           string `json:"id"`             // 信息系统业务id
	Name         string `json:"name"`           // 信息系统名称
	OnlineStatus string `json:"online_status"`  //信息系统的状态，草稿，建设中，上线，已停用
	Description  string `json:"description"`    // 信息系统描述
	CreatedAt    int64  `json:"created_at"`     // 创建时间
	CreatedByUID string `json:"created_by_uid"` // 创建用户ID
	UpdatedAt    int64  `json:"updated_at"`     // 更新时间
	UpdatedByUID string `json:"updated_by_uid"` // 更新用户ID
}

type DataSourcesPrecision struct {
	DataSourceID uint64 `json:"data_source_id"` // 数据源雪花id
	ID           string `json:"id"`             // 数据源业务id
	InfoSystemID string `json:"info_system_id"` // 信息系统id
	Name         string `json:"name"`           // 数据源名称
	CatalogName  string `json:"catalog_name"`   // 数据源catalog名称
	Type         int32  `json:"type"`           // 数据库类型
	TypeName     string `json:"type_name"`      // 数据库类型名称
	Host         string `json:"host"`           // 连接地址
	Port         int32  `json:"port"`           // 端口
	Username     string `json:"username"`       // 用户名
	DatabaseName string `json:"database_name"`  // 数据库名称
	Schema       string `json:"schema"`         // 数据库模式
	SourceType   int32  `json:"source_type"`    // 数据源类型 1:记录型、2:分析型
	CreatedByUID string `json:"created_by_uid"` // 创建人id
	CreatedAt    int64  `json:"created_at"`     // 创建时间
	UpdatedByUID string `json:"updated_by_uid"` // 更新人id
	UpdatedAt    int64  `json:"updated_at"`     // 更新时间
}
type DataSources struct {
	DataSourceID uint64    `json:"data_source_id"` // 数据源雪花id
	ID           string    `json:"id"`             // 数据源业务id
	InfoSystemID string    `json:"info_system_id"` // 信息系统id
	Name         string    `json:"name"`           // 数据源名称
	CatalogName  string    `json:"catalog_name"`   // 数据源catalog名称
	Type         int32     `json:"type"`           // 数据库类型
	TypeName     string    `json:"type_name"`      // 数据库类型名称
	Host         string    `json:"host"`           // 连接地址
	Port         int32     `json:"port"`           // 端口
	Username     string    `json:"username"`       // 用户名
	DatabaseName string    `json:"database_name"`  // 数据库名称
	Schema       string    `json:"schema"`         // 数据库模式
	SourceType   int32     `json:"source_type"`    // 数据源类型 1:记录型、2:分析型
	CreatedByUID string    `json:"created_by_uid"` // 创建人id
	CreatedAt    time.Time `json:"created_at"`     // 创建时间
	UpdatedByUID string    `json:"updated_by_uid"` // 更新人id
	UpdatedAt    time.Time `json:"updated_at"`     // 更新时间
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

//region GetDepartmentList

type QueryPageReqParam struct {
	Offset int    `json:"offset" form:"offset,default=1" binding:"min=1" default:"1"`                           // 页码
	Limit  int    `json:"limit" form:"limit,default=10" binding:"min=0,max=100" default:"10"`                   // 每页大小，为0时不分页
	ID     string `json:"id" form:"id" binding:"omitempty,uuid" example:"4a5a3cc0-0169-4d62-9442-62214d8fcd8d"` // 对象id
}

type QueryPageReapParam struct {
	Entries    []*SummaryInfo `json:"entries" binding:"required"`                      // 对象列表
	TotalCount int64          `json:"total_count" binding:"required,ge=0" example:"3"` // 当前筛选条件下的对象数量
}
type SummaryInfo struct {
	ID   string `json:"id" `  // 对象ID
	Name string `json:"name"` // 对象名称
	Type string `json:"type"` // 对象类型
	Path string `json:"path"` // 对象路径

	PathID string `json:"path_id"` // 对象ID路径
	Expand bool   `json:"expand"`  // 是否能展开
}

//endregion

//region GetDepartmentList

type GetDepartmentPrecisionRes struct {
	Departments []*DepartmentInternal `json:"departments"`
}
type DepartmentInternal struct {
	ID               string `gorm:"column:id;primaryKey" json:"id"`         // 对象ID
	Name             string `gorm:"column:name;not null" json:"name"`       // 对象名称
	PathID           string `gorm:"column:path_id;not null" json:"path_id"` // 路径ID
	Path             string `gorm:"column:path;not null" json:"path"`       // 路径
	Type             int32  `gorm:"column:type" json:"type"`                // 类型
	Expand           bool   `json:"expand"`                                 // 是否能展开
	ObjectAttributes `json:"attributes"`
	DeletedAt        int32 `gorm:"column:deleted_at;not null;softDelete:milli" json:"deleted_at"` // 删除时间(逻辑删除)
}

type ObjectAttributes struct {
	CreditCode string `json:"uniform_credit_code"` // 统一社会信用代码
}

//endregion

//region GetDepartmentByPath

type GetDepartmentByPathReq struct {
	Paths []string `json:"paths" binding:"required,gt=0,unique"`
}

type GetDepartmentByPathRes struct {
	Departments map[string]*DepartmentInternal `json:"departments"`
}

//endregion

// region QueryDataGrade

type QueryDataGradeReq struct {
	Ids string `uri:"ids"`
}

type QueryDataGradeResp struct {
	Entries []HierarchyTag
}

type HierarchyTag struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	SortWeight  int    `json:"sort_weight"`  //排序值
	Description string `json:"description"`  // 标签描述
	LabelPath   string `json:"name_display"` //  标签路径
}

//endregion

// region ConfigurationCenterDriven

type GetLabelByIdRes struct {
	ID          string `json:"id"`           // 标签id
	Name        string `json:"name"`         // 标签名称
	SortWeight  int    `json:"sort_weight"`  //排序值
	Description string `json:"description"`  // 标签描述
	LabelIcon   string `json:"icon"`         //  标签颜色
	LabelPath   string `json:"name_display"` //  标签路径
}

type GetLabelByIdsRes struct {
	Entries []*GetLabelByIdRes `json:"entries"` // 标签
}

//endregion

// region GetProcessBindByAuditType

type GetProcessBindByAuditTypeReq struct {
	AuditType string `json:"audit_type" uri:"audit_type" binding:"required,VerifyNameEn"` // 审核类型
}

type GetProcessBindByAuditTypeRes struct {
	ID          string `json:"id"`         // id
	AuditType   string `json:"audit_type"` // 审核类型
	ProcDefKey  string `json:"proc_def_key"`
	ServiceType string `json:"service_type"`
}

//endregion

// region DeleteProcessBindByAuditType

type DeleteProcessBindByAuditTypeReq struct {
	AuditType string `json:"audit_type" uri:"audit_type" binding:"required,VerifyNameEn"` // 审核类型
}

//endregion

// region thirdPart Address

type GetThirdPartyAddressRes struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
}

//endregion

//region 查询用户的角色

type Role struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	System int    `json:"system"`
}

//endregion

// region 应用授权信息
type Apps struct {
	ID             string   `json:"id" example:"f5600699-b4c8-443e-a37e-39e3fd5d2159"`                                                                // 应用ID
	Name           string   `json:"name" example:"name"`                                                                                              // 应用名称
	Description    string   `json:"description" example:"description"`                                                                                // 应用描述
	AccountName    string   `json:"account_name" example:"account_name"`                                                                              // 账号名称
	AccountID      string   `json:"account_id" example:"f5600699-b4c8-443e-a37e-39e3fd5d2159"`                                                        // 账号Id
	AuthorityScope []string `json:"authority_scope" example:"demand_task,business_grooming,standardization,resource_management,configuration_center"` // 权限范围
	CreatedAt      int64    `json:"created_at" example:"1684301771000"`                                                                               // 创建时间
	CreatedName    string   `json:"creator_name" example:"创建人名称"`                                                                                     //创建人
	UpdatedAt      int64    `json:"updated_at" example:"1684301771000"`                                                                               // 更新时间
	UpdatedName    string   `json:"updater_name" example:"更新人名称"`                                                                                     //更新人

}

// endregion
type AppList struct {
	Entries    []Apps `json:"entries"`
	TotalCount int    `json:"total_count"`
}

func (a *AppList) CheckAppIDExists(id string) bool {
	for _, v := range a.Entries {
		if v.ID == id {
			return true
		}
	}
	return false
}

// 应用，仅包含部分字段，需要时再补充缺少的字段
type Application struct {
	// ID
	ID string `json:"id,omitempty"`
	// 名称
	Name string `json:"name,omitempty"`
}

//region Generate 编码列表

type CodeList struct {
	// 编码列表
	Entries []string `json:"entries,omitempty"`
	// 编码的数量
	TotalCount int `json:"total_count,omitempty"`
}

const (
	GenerateCodeIdDataView        = "13daf448-d9c4-11ee-81aa-005056b4b3fc"
	GenerateCodeIdDataCatalog     = "28fa2073-2b5f-4ab5-9630-c73800fed3e5"
	GenerateCodeIdApi             = "15d8b9f8-f87b-11ee-aeae-005056b4b3fc"
	GenerateCodeIdDataRequirement = "cef39a5e-dc4f-11ee-b798-005056b4b3fc"
)

//endregion

// region   GetGlobalConfig

type GetConfigValueReq struct {
	Key string `query:"key"` // 配置表中对应的key
}

type GetConfigValueRes struct {
	Key   string `json:"key" example:"AISampleDataShow"` // 配置表中的key的值
	Value string `json:"value" example:"YES"`            // 配置表中的value的值
}

// endregion
// User 定义用户结构。仅包含用到的属性，需要其他属性时再补充。
type User struct {
	// 用户 ID
	ID string `json:"id,omitempty"`
	// 用户显示名
	Name string `json:"name,omitempty"`
	// 用户所属的部门。因为用户可以属于多个部门，所以是个 slice。
	ParentDeps []DepartmentPath `json:"parent_deps,omitempty"`
}

// DepartmentPath 定义用户部门的层级结构，由高到低。
type DepartmentPath []Department

// Department 定义部门对象。type 属性仅支持 department，可以忽略。
type Department struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// GetUserOptions 定义获取用户的选项。
type GetUserOptions struct {
	// 需要获取的 User 的字段列表
	Fields []Field
}

// Field 定义对象的字段
type Field string

// 仅定义了需要用到的字段，需要其他字段时再补充。
const (
	// 用户显示名
	FieldName Field = "name"
	// 父部门信息
	FieldParentDeps Field = "parent_deps"
)

type QueryDepartmentPageResp struct {
	Entries    []*DepartmentInternal `json:"entries" binding:"required"`                      // 对象列表
	TotalCount int64                 `json:"total_count" binding:"required,ge=0" example:"3"` // 当前筛选条件下的对象数量
}
