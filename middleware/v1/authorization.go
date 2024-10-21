package v1

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	deploywebservice "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/deploy_web_service"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/rest/ginx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreateProductAuthorizationValidator 创建产品授权码验证器中间件
func (m *Middleware) CreateProductAuthorizationValidator(product, module string, graceDays int, inspector middleware.LicenseValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 链路埋点
		var err error
		ctx, span := trace.StartInternalSpan(c.Request.Context())
		defer func() { trace.TelemetrySpanEnd(span, err) }()
		// 获取产品授权码信息
		query := map[string]string{deploywebservice.QUERY_FIELD_PRODUCT: "anyfabric"}
		res, err := m.deployWebSvc.GetLicense(ctx, query)
		// 获取产品授权码信息失败，校验不通过
		if err != nil {
			log.WithContext(c.Request.Context()).Error("VerifyProductAuthorization DeployWebServiceDriven.GetLicense", zap.Error(err))
			details := map[string]any{"[deploy-web-service] [GET /license]": err}
			ginx.AbortResponseWithCode(c, http.StatusUnauthorized, errorcode.WithDetail(errorcode.ProductNoValidAuthorization, details))
			return
		}
		// 匹配指定授权码信息
		var license *deploywebservice.LicenseInfo
		for _, authCode := range res.AnyFabric {
			if authCode.Type == product && authCode.Model == module {
				license = authCode
				break
			}
		}
		// 没有匹配到指定授权码，校验不通过
		if license == nil {
			errMsg := "No specified license"
			log.WithContext(c.Request.Context()).Error("VerifyProductAuthorization ", zap.Error(errors.New(errMsg)))
			details := map[string]any{"business error": errMsg}
			ginx.AbortResponseWithCode(c, http.StatusUnauthorized, errorcode.WithDetail(errorcode.ProductNoValidAuthorization, details))
			return
		}
		// 授权码无效，校验不通过
		if !utils.IsArrayContain(license.Status, validLicenseStatus) {
			details := map[string]any{
				"status": license.Status,
			}
			ginx.AbortResponseWithCode(c, http.StatusUnauthorized, errorcode.WithDetail(errorcode.ProductNoValidAuthorization, details))
			return
		}
		// 授权码过期，校验不通过
		if isLicenseExpired(license, time.Now(), graceDays) {
			details := map[string]any{
				"activeTime": license.ActiveTime,
				"endTime":    license.EndTime,
				"expiredDay": license.ExpiredDay,
				"graceDays":  graceDays,
			}
			ginx.AbortResponseWithCode(c, http.StatusUnauthorized, errorcode.WithDetail(errorcode.ProductNoValidAuthorization, details))
			return
		}
		// 没有额外校验逻辑，校验通过
		if inspector == nil {
			return
		}
		// 未通过校验，返回错误细节
		isValid, message := inspector(ctx, license)
		if !isValid {
			details := map[string]any{license.License: message}
			ginx.AbortResponseWithCode(c, http.StatusUnauthorized, errorcode.WithDetail(errorcode.ProductNoValidAuthorization, details))
		}
	}
}

// 校验许可证是否过期
func isLicenseExpired(license *deploywebservice.LicenseInfo, currentTime time.Time, graceDays int) bool {
	// 永久许可不会过期
	if license.ExpiredDay == "-1" {
		return false
	}
	// 解析激活时间
	startTime, err := time.Parse(license.ActiveTime, time.RFC3339Nano)
	if err != nil {
		return true
	}
	// 解析有效天数
	livingDays, err := strconv.Atoi(license.ExpiredDay)
	if err != nil {
		return true
	}
	// 计算失效时间
	endTime := startTime.AddDate(0, 0, livingDays+graceDays)
	// 检查是否过期
	return currentTime.After(endTime)
}

// 产品标识枚举
const (
	// AnyFabric2企业版
	ANYFABRIC_ENTERPRISE2 = "enterprise2"
	// AnyFabric ExChange2
	ANYFABRIC_EXCHANGE2 = "exchange2"
)

// 功能模块标识枚举
const (
	// 主模块
	MAIN_MODULE = "enterprise2"
	// 认知助手
	COGNITIVE_ASSISTANT = "cognitive-assistant"
	// 业务域管理
	BUSINESS_DOMAIN_MANAGEMENT = "bdm"
	// AnyDATA基础套件
	ANYDATA_BASIC_SUITE = "anydata"
	// 指标管理
	METRICS_MANAGEMENT = "mm"
)

// AnyFabric主模块授权等级枚举
const (
	AUTH_LEVEL_T1 = "t1"
	AUTH_LEVEL_T2 = "t2"
	AUTH_LEVEL_T3 = "t3"
	AUTH_LEVEL_T4 = "t4"
	AUTH_LEVEL_T5 = "t5"
)

// 有效许可证状态列表
var validLicenseStatus = []string{deploywebservice.LICENSE_STATUS_ACTIVED, deploywebservice.LICENSE_STATUS_EXPIRED}
