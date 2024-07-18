package errorcode

func init() {
	RegisterErrorCode(configurationCenterErrorMap)
}

const configurationCenterPreCoder = "ServiceCall.ConfigurationCenter."
const (
	GetThirdPartyAddr = configurationCenterPreCoder + "GetThirdPartyAddr"
)

var configurationCenterErrorMap = ErrorCode{
	GetThirdPartyAddr: {
		Description: "获取配置中心第三方地址失败",
		Cause:       "",
		Solution:    "请重试",
	},
}
