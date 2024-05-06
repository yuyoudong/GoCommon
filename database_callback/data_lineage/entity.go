package data_lineage

// LineageTable   血缘图谱的表
type LineageTable struct {
	UUID           string `json:"uuid"`
	BusinessName   string `json:"business_name"`
	TechnicalName  string `json:"technical_name"`
	Comment        string `json:"comment"`
	TableType      string `json:"table_type"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
	DatasourceID   string `json:"datasource_id"`
	DatasourceName string `json:"datasource_name"`
	FormViewID     string `json:"form_view_id"`
	MetadataFormId string `json:"metadata_form_id"`
	OwnerId        string `json:"owner_id"`
	OwnerName      string `json:"owner_name"`
	DepartmentID   string `json:"department_id"`
	DepartmentName string `json:"department_name"`
	InfoSystemID   string `json:"info_system_id"`
	InfoSystemName string `json:"info_system_name"`
	DatabaseName   string `json:"database_name"`
	CatalogName    string `json:"catalog_name"`
	CatalogAddr    string `json:"catalog_addr"`
	CatalogType    string `json:"catalog_type"`
	UniqueID       string `json:"unique_id"`
}

type LineageField struct {
	UniqueID       string `json:"unique_id"`
	UUID           string `json:"uuid"`
	BusinessName   string `json:"business_name"`
	TechnicalName  string `json:"technical_name"`
	Comment        string `json:"comment"`
	DataType       string `json:"table_type"`
	PrimaryKey     string `json:"primary_key"`
	TableUUID      string `json:"table_uuid"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
	ExpressionName string `json:"expression_name"`
	ColumnUIDS     string `json:"column_uids"`
}

type LineageIndicator struct {
	UUID              string `json:"uuid"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Code              string `json:"code"`
	IndicatorType     string `json:"indicator_type"`
	Expression        string `json:"expression"`
	AtomicIndicatorID string `json:"atomic_indicator_id"`
	TimeRestrict      string `json:"time_restrict"`
	ModifierRestrict  string `json:"modifier_restrict"`
	OwnerUID          string `json:"owner_uid"`
	OwnerName         string `json:"owner_name"`
	DepartmentID      string `json:"department_id"`
	DepartmentName    string `json:"department_name"`
	CreatedAt         int64  `json:"created_at"`
	UpdatedAt         int64  `json:"updated_at"`
	ColumnUIDS        string `json:"column_uids"`
}

// region fetcherModel

// DepartmentInfo 部门信息  来自DepartmentInternal
type DepartmentInfo struct {
	ID     string `json:"id" `     // 对象ID
	Name   string `json:"name"`    // 对象名称
	Type   string `json:"type"`    // 对象类型
	Path   string `json:"path"`    // 对象路径
	PathID string `json:"path_id"` // 对象ID路径
}

// InfoSystemInfo 信息系统
type InfoSystemInfo struct {
	ID          string `json:"id"`          // 信息系统业务id
	Name        string `json:"name"`        // 信息系统名称
	Description string `json:"description"` // 信息系统描述
}

// UserInfo 用户信息
type UserInfo struct {
	ID   string `json:"id"`   // 用户ID
	Name string `json:"name"` // 用户名称
}

//endregion
