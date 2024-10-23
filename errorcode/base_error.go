package errorcode

import (
	"encoding/json"
	"net/http"
)

func init() {
	RegisterErrorCode(baseErrorMap)
}

const baseErrorPreCode = "ServiceCall.Base."
const (
	BadRequestError        = baseErrorPreCode + "BadRequestError"
	DoRequestError         = baseErrorPreCode + "DoRequestError"
	ReadResponseError      = baseErrorPreCode + "ReadResponseError"
	RequestFailedError     = baseErrorPreCode + "RequestFailedErrors"
	UnmarshalResponseError = baseErrorPreCode + "UnmarshalResponseError"
)

var baseErrorMap = ErrorCode{

	BadRequestError: {
		Description: "调用服务参数或配置错误",
		Solution:    "请检查参数和调用服务的配置",
	},
	DoRequestError: {
		Description: "服务请求错误",
		Solution:    "请检查参数和调用服务的配置",
	},
	ReadResponseError: {
		Description: "读取服务返回数据错误",
		Solution:    "请联系技术人员",
	},
	RequestFailedError: {
		Description: "服务请求错误",
		Solution:    "请检查参数和调用服务的配置",
	},
	UnmarshalResponseError: {
		Description: "解析服务返回值错误",
		Solution:    "请检查服务和返回值",
	},
}

type UnmarshalResponseErrorDetail struct {
	// error json.Unmarshal return
	Error string `json:"error,omitempty"`
	// response body was unmarshal by json
	Body json.RawMessage `json:"body,omitempty"`
}

func NewRequestFailedError(resp *http.Response, body []byte) error {
	return WithDetail(RequestFailedError, map[string]any{
		"status": resp.Status,
		"url":    resp.Request.URL,
		"header": resp.Header,
		"body":   json.RawMessage(body),
	})
}

func NewUnmarshalResponseError(err error, responseBody []byte) error {
	return Detail(UnmarshalResponseError, &UnmarshalResponseErrorDetail{Error: err.Error(), Body: responseBody})
}
