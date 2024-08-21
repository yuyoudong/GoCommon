package v1

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOperation_SimplifiedChineseName(t *testing.T) {
	tests := []struct {
		name string
		o    Operation
		want string
	}{
		{
			name: "未定义的操作",
			o:    "Hello Kitty",
			want: "未知操作",
		},
		{
			name: "生成接口",
			o:    OperationGenerateAPI,
			want: "生成接口",
		},
		{
			name: "注册接口",
			o:    OperationRegisterAPI,
			want: "注册接口",
		},
		{
			name: "修改接口",
			o:    OperationUpdateAPI,
			want: "修改接口",
		},
		{
			name: "设置接口权限",
			o:    OperationSetAPIAuthorization,
			want: "设置接口权限",
		},
		{
			name: "发布接口",
			o:    OperationPublicAPI,
			want: "发布接口",
		},
		{
			name: "删除接口",
			o:    OperationDeleteAPI,
			want: "删除接口",
		},
		{
			name: "查看接口调用信息",
			o:    OperationGetAPIAuthInfo,
			want: "查看接口调用信息",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.o.SimplifiedChineseName()
			assert.Equal(t, tt.want, got)
		})
	}
}
