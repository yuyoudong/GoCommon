package v1

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	audit_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
)

func Test_operatorTypeFromContext(t *testing.T) {
	tests := []struct {
		name  string
		value any // 仅当非 nil 时调用 gin.Context.Set()
		want  audit_v1.OperatorType
	}{
		{
			name:  "应用",
			value: interception.TokenTypeClient,
			want:  audit_v1.OperatorAPP,
		},
		{
			name:  "用户",
			value: interception.TokenTypeUser,
			want:  audit_v1.OperatorAuthenticatedUser,
		},
		{
			name:  "未定义的 TokenType",
			value: 2,
			want:  audit_v1.OperatorUnknown,
		},
		{
			name: "缺少 TokenType",
			want: audit_v1.OperatorUnknown,
		},
		{
			name:  "不是 TokenType 数据类型",
			value: "0",
			want:  audit_v1.OperatorUnknown,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &gin.Context{}
			if tt.value != nil {
				c.Set(interception.TokenType, tt.value)
			}
			got := operatorTypeFromContext(c)
			assert.Equal(t, tt.want, got)
		})
	}
}
