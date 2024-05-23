package errorcode

func init() {
	RegisterErrorCode(dataViewErrorMap)
}

const dataViewPreCoder = "ServiceCall.DataView."
const (
	CascadeDeleteSubjectDomainViewRelatedError = dataViewPreCoder + "CascadeDeleteSubjectDomainViewRelatedError"
	QueryViewCountError                        = dataViewPreCoder + "QueryViewCountError"
)

var dataViewErrorMap = ErrorCode{
	CascadeDeleteSubjectDomainViewRelatedError: {
		Description: "刪除主题域下绑定的视图关联失败",
		Solution:    "",
	},
	QueryViewCountError: {
		Description: "查询视图数量错误",
		Solution:    "请联系管理员",
	},
}
