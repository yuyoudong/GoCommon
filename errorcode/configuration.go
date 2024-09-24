package errorcode

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"encoding/json"
	"go.uber.org/zap"
)

func init() {
	RegisterErrorCode(configurationCenterErrorMap)
}

const configurationCenterPreCoder = "ServiceCall.ConfigurationCenter."
const (
	GetThirdPartyAddr = configurationCenterPreCoder + "GetThirdPartyAddr"
	// 获取应用失败
	GetApplicationFailure = configurationCenterPreCoder + "GetApplicationFailure"
)

var configurationCenterErrorMap = ErrorCode{
	GetThirdPartyAddr: {
		Description: "获取配置中心第三方地址失败",
		Cause:       "",
		Solution:    "请重试",
	},
	GetApplicationFailure: {
		Description: "获取应用失败",
	},
}

type GetApplicationFailureDetail struct {
	// 应用 ID
	ID string `json:"id,omitempty"`
	// http response status code
	StatusCode int `json:"status_code,omitempty"`
	// http response body
	Body json.RawMessage `json:"body,omitempty"`
}

func NewGetApplicationFailure(id string, statusCode int, body []byte) error {
	log.Error("NewGetApplicationFailure http status error", zap.String("id", id), zap.Int("status", statusCode), zap.String("body", string(body)))
	return Detail(GetApplicationFailure, &GetApplicationFailureDetail{ID: id, StatusCode: statusCode, Body: body})
}
