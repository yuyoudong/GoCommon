package authorization

type Driven interface {
	Resource
	Role
	Authorization
}

const (
	ACCESSOR_TYPE_USER       = "user"
	ACCESSOR_TYPE_DEPARTMENT = "department"
	ACCESSOR_TYPE_GROUP      = "group"
	ACCESSOR_TYPE_ROLE       = "role"
	ACCESSOR_TYPE_APP        = "app"
)

const (
	RESOURCE_TYPE_MENUS = "af_menus"
)

const (
	INCLUDE_OBLIGATION_TYPES = "obligation_types" //义务类型
	INCLUDE_OBLIGATIONS      = "obligations"      //义务
)

const (
	DATA_VIEW_RESOURCE_NAME   = "data_view"
	SUB_VIEW_RESOURCE_NAME    = "data_view_row_column_rule"
	API_RESOURCE_NAME         = "af_api"
	SUB_SERVICE_RESOURCE_NAME = "af_api_row_rule"
)
