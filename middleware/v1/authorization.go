package v1

import (
	"net/http"
	"strconv"
	"time"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware"
	deploywebservice "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/deploy_web_service"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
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
			log.WithContext(c.Request.Context()).Error("VerifyProductAuthorization DeployWebServiceDriven.GetLicense ", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusBadRequest, errResBody(module, GET_LICENSE_FAIL))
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
			c.AbortWithStatusJSON(http.StatusBadRequest, errResBody(module, LICENSE_NOT_FOUND))
			return
		}
		// 授权码未激活或已失效，校验不通过
		if !utils.IsArrayContain(license.Status, validLicenseStatus) {
			c.AbortWithStatusJSON(http.StatusBadRequest, errResBody(module, errCodeTail[license.Status]))
			return
		}
		// 授权码过期，校验不通过
		if isLicenseExpired(license, time.Now(), graceDays) {
			c.AbortWithStatusJSON(http.StatusBadRequest, errResBody(module, errCodeTail[deploywebservice.LICENSE_STATUS_EXPIRED]))
			return
		}
		// 没有额外校验逻辑，校验通过
		if inspector == nil {
			return
		}
		// 未通过校验，返回错误细节
		if bizErr := inspector(ctx, license); bizErr != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, bizErr)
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
	// 检查是否过期
	endTime := startTime.AddDate(0, 0, livingDays+graceDays)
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

// 错误码尾段
var errCodeTail = map[string]string{
	deploywebservice.LICENSE_STATUS_EXPIRED:     "LicenseExpired",
	deploywebservice.LICENSE_STATUS_LASPED:      "LicenseLasped",
	deploywebservice.LICENSE_STATUS_NOT_ACTIVED: "LicenseNotActived",
}

const (
	GET_LICENSE_FAIL  = "GetLicenseFail"
	LICENSE_NOT_FOUND = "LicenseNotFound"
)

// 构建业务错误响应体
func errResBody(module, cause string) *errorcode.ErrorCodeFullInfo {
	errResBody := errInfo[cause]
	errResBody.Code = errorcode.PublicModelName + "." + errCodeMid[module] + "." + cause
	errResBody.Description = "操作失败"
	return &errResBody
}

// 错误码中段
var errCodeMid = map[string]string{
	MAIN_MODULE:                "MainModule",
	COGNITIVE_ASSISTANT:        "CognitiveAssistant",
	BUSINESS_DOMAIN_MANAGEMENT: "BusinessDomainManagement",
	ANYDATA_BASIC_SUITE:        "AnyDATA",
	METRICS_MANAGEMENT:         "MetricsManagement",
}

// 错误信息
var errInfo = map[string]errorcode.ErrorCodeFullInfo{
	errCodeTail[deploywebservice.LICENSE_STATUS_EXPIRED]: {
		Cause:    "当前许可证已过期",
		Solution: "请更新许可证",
	},
	errCodeTail[deploywebservice.LICENSE_STATUS_LASPED]: {
		Cause:    "当前许可证已失效",
		Solution: "请重新添加有效许可证并激活",
	},
	errCodeTail[deploywebservice.LICENSE_STATUS_NOT_ACTIVED]: {
		Cause:    "当前许可证未激活",
		Solution: "请激活许可证",
	},
	LICENSE_NOT_FOUND: {
		Cause:    "指定许可证未授权",
		Solution: "请添加并激活许可证",
	},
	GET_LICENSE_FAIL: {
		Cause:    "获取指定许可证信息失败",
		Solution: "请检查许可证管理服务",
	},
}
