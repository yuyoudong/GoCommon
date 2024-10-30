package v1

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	audit_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	configuration_center_mock "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center/mock"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/test"
)

func Test_operatorFromContextWithClient(t *testing.T) {
	type args struct {
		c    *gin.Context
		spec configuration_center_mock.MockDrivenSpec
	}
	tests := []struct {
		name string
		args args
		want *audit_v1.Operator
	}{
		{
			name: "未知",
			args: args{
				c: test.NewGinContext(&test.GinContextSpec{
					Request: test.HTTPRequestSpec{
						Header: map[string][]string{
							"User-Agent": {
								test.UserAgentFirefox,
							},
							"X-Forwarded-For": {
								"1.2.3.4",
							},
						},
					},
				}),
			},
			want: &audit_v1.Operator{
				Type: audit_v1.OperatorUnknown,
				Agent: &audit_v1.Agent{
					Type: audit_v1.AgentWeb,
					IP:   "1.2.3.4",
					IPs: []string{
						"1.2.3.4",
					},
				},
			},
		},
		{
			name: "用户",
			args: args{
				c: test.NewGinContext(&test.GinContextSpec{
					Keys: map[string]any{
						interception.TokenType: interception.TokenTypeUser,
						interception.InfoName:  &middleware.User{ID: "user-id", Name: "user-name"},
					},
					Request: test.HTTPRequestSpec{
						Header: map[string][]string{
							"User-Agent": {
								test.UserAgentFirefox,
							},
							"X-Forwarded-For": {
								"1.2.3.4",
							},
						},
					},
				}),
				spec: configuration_center_mock.MockDrivenSpec{
					GetUser: configuration_center_mock.MockDriven_GetUserSpec{
						Times: 1,
						ID:    "user-id",
						Opts: configuration_center.GetUserOptions{
							Fields: []configuration_center.Field{
								configuration_center.FieldName,
								configuration_center.FieldParentDeps,
							},
						},
						User: &configuration_center.User{
							ID:   "user-id",
							Name: "user-name",
							ParentDeps: []configuration_center.DepartmentPath{
								{
									{
										ID:   "department-id-0-0",
										Name: "department-name-0-0",
									},
									{
										ID:   "department-id-0-1",
										Name: "department-name-0-1",
									},
									{
										ID:   "department-id-0-2",
										Name: "department-name-0-2",
									},
									{
										ID:   "department-id-0-3",
										Name: "department-name-0-3",
									},
								},
								{
									{
										ID:   "department-id-1-0",
										Name: "department-name-1-0",
									},
									{
										ID:   "department-id-1-1",
										Name: "department-name-1-1",
									},
									{
										ID:   "department-id-1-2",
										Name: "department-name-1-2",
									},
									{
										ID:   "department-id-1-3",
										Name: "department-name-1-3",
									},
								},
							},
						},
					},
				},
			},
			want: &audit_v1.Operator{
				Type: audit_v1.OperatorAuthenticatedUser,
				ID:   "user-id",
				Name: "user-name",
				Department: []audit_v1.Department{
					{
						ID:   "department-id-0-0/department-id-0-1/department-id-0-2/department-id-0-3",
						Name: "department-name-0-0/department-name-0-1/department-name-0-2/department-name-0-3",
					},
					{
						ID:   "department-id-1-0/department-id-1-1/department-id-1-2/department-id-1-3",
						Name: "department-name-1-0/department-name-1-1/department-name-1-2/department-name-1-3",
					},
				},
				Agent: &audit_v1.Agent{
					Type: audit_v1.AgentWeb,
					IP:   "1.2.3.4",
					IPs: []string{
						"1.2.3.4",
					},
				},
			},
		},
		{
			name: "应用",
			args: args{
				c: test.NewGinContext(&test.GinContextSpec{
					Keys: map[string]any{
						interception.TokenType: interception.TokenTypeClient,
						interception.InfoName:  &middleware.User{ID: "app-id", Name: "app-name"},
					},
					Request: test.HTTPRequestSpec{
						Header: map[string][]string{
							"User-Agent": {
								test.UserAgentFirefox,
							},
							"X-Forwarded-For": {
								"1.2.3.4",
							},
						},
					},
				}),
			},
			want: &audit_v1.Operator{
				Type: audit_v1.OperatorAPP,
				ID:   "app-id",
				Name: "app-name",
				Agent: &audit_v1.Agent{
					Type: audit_v1.AgentWeb,
					IP:   "1.2.3.4",
					IPs: []string{
						"1.2.3.4",
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// mock configuration_center.Driven
			mockDriven := configuration_center_mock.NewMockDriven(ctrl)
			configuration_center_mock.SetMockDriven(mockDriven.EXPECT(), &tt.args.spec)

			got := operatorFromContextWithClient(tt.args.c, mockDriven)
			assert.Equal(t, tt.want, got)
		})
	}
}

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
