package errorcode

import "encoding/json"

func init() {
	RegisterErrorCode(authServiceErrorMap)
}

const authServicePreCoder = "ServiceCall.AuthService."

const (
	// 获取策略列表失败
	ListPoliciesFailure = authServicePreCoder + "ListPoliciesFailure"
)

var authServiceErrorMap = ErrorCode{
	ListPoliciesFailure: {
		Description: "获取策略列表失败",
	},
}

type ListPoliciesFailureDetail struct {
	// http response status code
	StatusCode int `json:"status_code,omitempty"`
	// http response body
	Body json.RawMessage `json:"body,omitempty"`
}

func NewListPoliciesFailure(statusCode int, body []byte) error {
	return Detail(ListPoliciesFailure, &ListPoliciesFailureDetail{StatusCode: statusCode, Body: body})
}
