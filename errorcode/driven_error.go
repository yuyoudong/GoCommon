package errorcode

// Model Name
const (
	drivenModelName = "Driven"
)

// Driven error
const (
	drivenPreCoder             = drivenModelName + "."
	GetRolesInfo               = drivenPreCoder + "GetRolesInfo"
	GetInfoSystemDetail        = drivenPreCoder + "GetInfoSystemDetail"
	GetAccessPermissionFailure = drivenPreCoder + "GetAccessPermissionFailure"
	GetDepartmentList          = drivenPreCoder + "GetDepartmentList"
	GetDepartmentPrecision     = drivenPreCoder + "GetDepartmentPrecision"
)

var drivenErrorMap = ErrorCode{

	GetAccessPermissionFailure: {
		Description: "配置中心获取访问权限失败",
		Cause:       "",
		Solution:    "",
	},
	GetRolesInfo: {
		Description: "配置中心获取访问权限失败",
		Cause:       "",
		Solution:    "",
	},
	GetInfoSystemDetail: {
		Description: "配置中心获取信息系统信息失败",
		Cause:       "",
		Solution:    "请重试",
	},
	GetDepartmentList: {
		Description: "配置中心获取部门列表失败",
		Cause:       "",
		Solution:    "请重试",
	},
	GetDepartmentPrecision: {
		Description: "配置中心获取部门失败",
		Cause:       "",
		Solution:    "请重试",
	},
}

func init() {
	RegisterErrorCode(drivenErrorMap)
}
