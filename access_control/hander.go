package access_control

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/enum"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
	"net/http"
)

type EnumScope enum.Object

var (
	ScopeAll               = enum.New[EnumScope](1, "All", "全部")
	ScopeCurrentDepartment = enum.New[EnumScope](2, "CurrentDepartment", "本部门")
)

func GetScopeEn(s string) string {
	if s == ScopeAll.Display {
		return ScopeAll.String
	}
	return ScopeCurrentDepartment.String
}

type PermissionResource struct {
	ServiceName    string `json:"service_name"`
	Path           string `json:"path"`
	Method         string `json:"method"`
	Action         string `json:"action"`
	Scope          string `json:"scope"`
	PermissionName string `json:"permission_name"`
}

func ServiceAC(rs []*PermissionResource) gin.HandlerFunc {
	return func(c *gin.Context) {
		ginx.ResOKJson(c, rs)
	}
}

type Client struct {
	client                *http.Client
	customHandlerRegister map[string]ACHandler
	services              map[string]string
}

type ACHandler func(ctx context.Context, serviceName string) ([]*PermissionResource, error)

func NewClient(client *http.Client) *Client {
	hosts := base.Service.ACHosts()
	c := &Client{
		client:                client,
		customHandlerRegister: make(map[string]ACHandler),
		services: lo.SliceToMap(hosts, func(item []string) (string, string) {
			return item[0], item[1]
		}),
	}
	//此处可以注册通的获取方法，因为有可能存在服务名称和路由中的不一致的情况
	return c
}

func (c *Client) Services() []string {
	return lo.Keys(c.services)
}

func (c *Client) GetACByServiceName(ctx context.Context, serviceName string) ([]*PermissionResource, error) {
	//如果有自定义的方法，那就走自定义的
	h, ok := c.customHandlerRegister[serviceName]
	if ok {
		return h(ctx, serviceName)
	}
	//大众的方法
	serviceHost := c.services[serviceName]
	if serviceHost == "" {
		return nil, fmt.Errorf("service %s is not exist", serviceName)
	}
	baseURL := serviceHost + "/api/%s/v1/ac"
	return base.GET[[]*PermissionResource](ctx, c.client, baseURL, nil)
}
