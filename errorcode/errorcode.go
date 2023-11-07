package errorcode

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agcodes"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/errorx/agerrors"
	"fmt"
	"regexp"
)

// Model Name
const (
	publicModelName = "Public"
)

// Public error
const (
	publicPreCoder = publicModelName + "."

	PublicInternalError         = publicPreCoder + "InternalError"
	PublicInvalidParameter      = publicPreCoder + "InvalidParameter"
	PublicInvalidParameterJson  = publicPreCoder + "InvalidParameterJson"
	PublicInvalidParameterValue = publicPreCoder + "InvalidParameterValue"
	PublicDatabaseError         = publicPreCoder + "DatabaseError"
	PublicRequestParameterError = publicPreCoder + "RequestParameterError"
	PublicUniqueIDError         = publicPreCoder + "PublicUniqueIDError"

	NotAuthentication          = publicPreCoder + "NotAuthentication"
	HydraException             = publicPreCoder + "HydraException"
	AuthenticationFailure      = publicPreCoder + "AuthenticationFailure"
	GetUserInfoFailure         = publicPreCoder + "GetUserInfoFailure"
	AuthorizationFailure       = publicPreCoder + "AuthorizationFailure"
	AccessTypeNotSupport       = publicPreCoder + "AccessTypeNotSupport"
	GetAccessPermissionFailure = publicPreCoder + "GetAccessPermissionFailure"
)

var publicErrorMap = ErrorCode{
	PublicInternalError: {
		description: "内部错误",
		cause:       "",
		solution:    "",
	},
	PublicInvalidParameter: {
		description: "参数值校验不通过",
		cause:       "",
		solution:    "请使用请求参数构造规范化的请求字符串。详细信息参见产品 API 文档",
	},
	PublicInvalidParameterJson: {
		description: "参数值校验不通过：json格式错误",
		solution:    "请使用请求参数构造规范化的请求字符串，详细信息参见产品 API 文档",
	},
	PublicInvalidParameterValue: {
		description: "参数值[param]校验不通过",
		cause:       "",
		solution:    "请使用请求参数构造规范化的请求字符串。详细信息参见产品 API 文档",
	},
	PublicDatabaseError: {
		description: "数据库异常",
		cause:       "",
		solution:    "请检查数据库状态",
	},
	PublicRequestParameterError: {
		description: "请求参数格式错误",
		cause:       "输入请求参数格式或内容有问题",
		solution:    "请输入正确格式的请求参数",
	},
	PublicUniqueIDError: {
		description: "ID生成失败",
		cause:       "",
		solution:    "",
	},
	NotAuthentication: {
		description: "无用户登录信息",
		cause:       "",
		solution:    "",
	},
	HydraException: {
		description: "授权服务异常",
		cause:       "",
		solution:    "",
	},
	AuthenticationFailure: {
		description: "用户登录已过期",
		cause:       "",
		solution:    "",
	},
	GetUserInfoFailure: {
		description: "获取用户信息失败",
		cause:       "",
		solution:    "",
	},
	AuthorizationFailure: {
		description: "暂无权限，您可联系系统管理员配置",
		cause:       "",
		solution:    "",
	},
	AccessTypeNotSupport: {
		description: "暂不支持的访问类型",
		cause:       "",
		solution:    "",
	},
	GetAccessPermissionFailure: {
		description: "配置中心获取访问权限失败",
		cause:       "",
		solution:    "",
	},
}

type ErrorCodeInfo struct {
	Code        string      `json:"code"`
	Description string      `json:"description"`
	Cause       string      `json:"cause"`
	Solution    string      `json:"solution"`
	Detail      interface{} `json:"detail,omitempty"`
}

type errorCodeInfo struct {
	description string
	cause       string
	solution    string
}

type ErrorCode map[string]errorCodeInfo

var errorCodeMap ErrorCode

func IsErrorCode(err error) bool {
	_, ok := err.(*agerrors.Error)
	return ok
}

func RegisterErrorCode(errCodes ...ErrorCode) {
	if errorCodeMap == nil {
		// errorCodeMap init
		errorCodeMap = ErrorCode{}
	}

	for _, m := range errCodes {
		for k := range m {
			if _, ok := errorCodeMap[k]; ok {
				// error code is not allowed to repeat
				panic(fmt.Sprintf("error code is not allowed to repeat, code: %s", k))
			}

			errorCodeMap[k] = m[k]
		}
	}
}

func init() {
	RegisterErrorCode(publicErrorMap)
}

func Desc(errCode string, args ...any) error {
	return newCoder(errCode, nil, args...)
}

func Detail(errCode string, err any, args ...any) error {
	return newCoder(errCode, err, args...)
}

func New(errorCode, description, cause, solution string, detail interface{}, errLink string) error {
	coder := agcodes.New(errorCode, description, cause, solution, detail, errLink)
	return agerrors.NewCode(coder)
}

func newCoder(errCode string, err any, args ...any) error {
	errInfo, ok := errorCodeMap[errCode]
	if !ok {
		errInfo = errorCodeMap[PublicInternalError]
		errCode = PublicInternalError
	}

	desc := errInfo.description
	if len(args) > 0 {
		desc = FormatDescription(desc, args...)
	}
	if err == nil {
		err = struct{}{}
	}

	coder := agcodes.New(errCode, desc, errInfo.cause, errInfo.solution, err, "")
	return agerrors.NewCode(coder)
}

// FormatDescription replace the placeholder in coder.Description
// Example:
// Description: call service [service_name] api [api_name] error,
// args:  configuration-center, create
// =>
// Description: call service [configuration-center] api [create] error,
func FormatDescription(s string, args ...interface{}) string {
	if len(args) <= 0 {
		return s
	}
	re, _ := regexp.Compile("\\[\\w+\\]")
	result := re.ReplaceAll([]byte(s), []byte("[%v]"))
	return fmt.Sprintf(string(result), args...)
}
