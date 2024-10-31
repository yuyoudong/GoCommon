package deploywebservice

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sync"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/utils"
	"go.uber.org/zap"
)

// DeployWebServiceDriven 部署服务从动适配器
type DeployWebServiceDriven interface {
	// GetLicense 获取所有授权码信息
	GetLicense(ctx context.Context, query map[string]string) (res *GetLicenseRes, err error)
}

type deployWebServiceDriven struct {
	client  *http.Client
	baseURL *url.URL
}

var (
	dwSvc  DeployWebServiceDriven
	dwOnce sync.Once
)

// NewDeployWebServiceDriven 创建DeployWebServiceDriven实例对象的构造函数
func NewDeployWebServiceDriven(client *http.Client) DeployWebServiceDriven {
	dwOnce.Do(func() {
		baseURL, err := url.Parse(base.Service.DeployWebServiceHost)
		if err != nil {
			panic(err)
		}
		dwSvc = &deployWebServiceDriven{
			client:  client,
			baseURL: baseURL,
		}
	})
	return dwSvc
}

// 查询参数字段枚举常量
const (
	QUERY_FIELD_PRODUCT = "product"
	QUERY_FIELD_COMBINE = "combine"
	QUERY_FIELD_STATUS  = "status"
	QUERY_FIELD_TYPE    = "type"
)

// 产品许可证状态枚举
const (
	LICENSE_STATUS_ACTIVED     = "actived"
	LICENSE_STATUS_EXPIRED     = "expired"
	LICENSE_STATUS_NOT_ACTIVED = "not_actived"
	LICENSE_STATUS_LASPED      = "lasped"
)

// 有效查询参数字段列表
var validQueryParams = []string{QUERY_FIELD_PRODUCT, QUERY_FIELD_COMBINE, QUERY_FIELD_STATUS, QUERY_FIELD_TYPE}

// GetLicense 获取所有授权码信息
func (d *deployWebServiceDriven) GetLicense(ctx context.Context, query map[string]string) (res *GetLicenseRes, err error) {
	// 链路埋点
	tCtx, span := trace.StartInternalSpan(ctx)
	defer func() { trace.TelemetrySpanEnd(span, err) }()
	// 构建请求URL
	baseURL := *d.baseURL
	params := url.Values{}
	for k, v := range query {
		if utils.IsArrayContain(k, validQueryParams) {
			params.Add(k, v)
		}
	}
	baseURL.Path = "/api/proton-application/v1/license"
	baseURL.RawQuery = params.Encode()
	// 发送请求
	resp, err := d.client.Get(baseURL.String())
	if err != nil {
		log.WithContext(tCtx).Error("GetLicense (*http.Client).Get", zap.Error(err))
		return
	}
	// 解析响应
	res, err = parseResBody[GetLicenseRes](resp)
	if err != nil {
		log.WithContext(tCtx).Error("GetLicense parseResBody", zap.Error(err))
	}
	return
}

// 反序列化响应体
func parseResBody[T any](resp *http.Response) (body *T, err error) {
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	body = new(T)
	err = json.Unmarshal(data, body)
	return
}
