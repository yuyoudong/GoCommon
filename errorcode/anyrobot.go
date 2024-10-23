package errorcode

import v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/anyrobot/uniquery/v1"

func init() {
	RegisterErrorCode(anyRobotErrorMap)
}

const anyRobotUniqueryPreCoder = "ServiceCall.AnyRobot.Uniquery."

const (
	// AnyRobot uniquery 返回的服务端错误
	AnyRobotUniqueryServerError = anyRobotUniqueryPreCoder + "ServerError"
)

var anyRobotErrorMap = ErrorCode{
	AnyRobotUniqueryServerError: {
		Description: "AnyRobot uniquery 服务端错误",
	},
}

func NewAnyRobotUniqueryServerError(status *v1.Status) error {
	return Detail(AnyRobotUniqueryServerError, status)
}
