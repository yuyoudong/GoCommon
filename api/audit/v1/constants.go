package v1

import (
	"github.com/mileusna/useragent"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/sets"
)

// BodyTypeResourceOperation 代表数据资源操作
const BodyTypeResourceOperation = "resource_operation"

// OperatorType 操作者类型
const (
	// 未知
	OperatorUnknown OperatorType = "Unknown"
	// 用户
	OperatorAuthenticatedUser OperatorType = "authenticated_user"
	// 应用
	OperatorAPP OperatorType = "app"
)

const (
	// 浏览器
	AgentWeb AgentType = "web"
	// 未知类型
	AgentUnknown AgentType = "unknown"
)

// agentWebUserAgentNameSet 定义被视为 AgentWeb 的 UserAgent.Name。UserAgent 由
// github.com/mileusna/useragent 解析 HTTP Header User-Agent 得到。
var agentWebUserAgentNameSet = sets.New(
	useragent.Chrome,
	useragent.Edge,
	useragent.Firefox,
	useragent.HeadlessChrome,
	useragent.InternetExplorer,
	useragent.Opera,
	useragent.OperaMini,
	useragent.OperaTouch,
	useragent.Safari,
	useragent.Vivaldi,
)

// Operation 枚举名称使用 CamelCase，包括动作和资源两部分。例如 ModifyLogicView
//
// Operation 枚举值使用 snake_case，与名称对应。例如 modify_logic_view
//
// TODO: 补充维度模型、指标相关 Operation
const (
	// 生成接口
	OperationGenerateAPI Operation = "generate_api"
	// 注册接口
	OperationRegisterAPI Operation = "register_api"
	// 修改接口
	OperationUpdateAPI Operation = "update_api"
	// 设置接口权限
	OperationSetAPIAuthorization Operation = "set_api_authorization"
	// 发布接口
	OperationPublicAPI Operation = "public_api"
	// 删除接口
	OperationDeleteAPI Operation = "delete_api"
	// 查看接口调用信息
	OperationGetAPIAuthInfo Operation = "get_api_auth_info"
	// 创建数据下载任务
	OperationCreateDataDownloadTask Operation = "create_data_download_task"
	// 删除数据下载任务
	OperationDeleteDataDownloadTask Operation = "delete_data_download_task"
	// 数据下载
	OperationDataDownload Operation = "data_download"
	// 创建维度模型
	OperationCreateDimensionModel Operation = "create_dimension_model"
	// 修改维度模型基本信息
	OperationUpdateDimensionModelBasicInfo Operation = "update_dimension_model_basic_info"
	// 修改维度模型配置信息
	OperationUpdateDimensionModelConfigInfo Operation = "update_dimension_model_config_info"
	// 删除维度模型
	OperationDeleteDimensionModel Operation = "delete_dimension_model"
	// 创建指标
	OperationCreateIndicator Operation = "create_indicator"
	// 编辑指标
	OperationUpdateIndicator Operation = "update_indicator"
	// 删除指标
	OperationDeleteIndicator Operation = "delete_indicator"
	// 查询指标结果
	OperationQueryIndicatorResult Operation = "query_indicator"
	// 新建逻辑视图
	OperationCreateLogicView Operation = "create_logic_view"
	// 修改逻辑视图基本信息
	OperationUpdateLogicViewBasicInfo Operation = "update_logic_view_basic_info"
	// 修改逻辑视图字段信息
	OperationUpdateLogicViewFieldInfo Operation = "update_logic_view_field_info"
	// 删除逻辑视图
	OperationDeleteLogicView Operation = "delete_logic_view"
	// 扫描数据源
	OperationScanDataSource Operation = "scan_data_source"
	// 上线逻辑视图
	OperationOnlineLogicView Operation = "online_logic_view"
	// 下线逻辑视图
	OperationOfflineLogicView Operation = "offline_logic_view"
	// 发布逻辑视图
	OperationPublishLogicView Operation = "publish_logic_view"
)

// Operation 的简体中文名称
const (
	// 未知操作
	OperationSimplifiedChineseNameUnknown string = "未知操作"

	// 生成接口
	OperationSimplifiedChineseNameGenerateAPI string = "生成接口"
	// 注册接口
	OperationSimplifiedChineseNameRegisterAPI string = "注册接口"
	// 修改接口
	OperationSimplifiedChineseNameUpdateAPI string = "修改接口"
	// 设置接口权限
	OperationSimplifiedChineseNameSetAPIAuthorization string = "设置接口权限"
	// 发布接口
	OperationSimplifiedChineseNamePublicAPI string = "发布接口"
	// 删除接口
	OperationSimplifiedChineseNameDeleteAPI string = "删除接口"
	// 查看接口调用信息
	OperationSimplifiedChineseNameGetAPIAuthInfo string = "查看接口调用信息"
	// 创建数据下载任务
	OperationSimplifiedChineseNameCreateDataDownloadTask string = "新建逻辑视图下载任务"
	// 删除数据下载任务
	OperationSimplifiedChineseNameDeleteDataDownloadTask string = "删除逻辑视图下载任务"
	// 下载数据
	OperationSimplifiedChineseNameDataDownload string = "下载逻辑视图"
	// 创建维度模型
	OperationSimplifiedChineseNameCreateDimensionModel string = "新建维度模型"
	// 修改维度模型基本信息
	OperationSimplifiedChineseNameUpdateDimensionModelBasicInfo string = "修改维度模型基本信息"
	// 修改维度模型配置信息
	OperationSimplifiedChineseNameUpdateDimensionModelConfigInfo string = "修改维度模型配置信息"
	// 删除维度模型
	OperationSimplifiedChineseNameDeleteDimensionModel string = "删除维度模型"
	// 创建指标
	OperationSimplifiedChineseNameCreateIndicator string = "新建指标"
	// 编辑指标
	OperationSimplifiedChineseNameUpdateIndicator string = "修改指标"
	// 删除指标
	OperationSimplifiedChineseNameDeleteIndicator string = "删除指标"
	// 查询指标结果
	OperationSimplifiedChineseNameQueryIndicatorResult string = "查看指标数据"
	// 新建逻辑视图
	OperationSimplifiedChineseNameCreateLogicView string = "新建逻辑视图"
	// 修改逻辑视图基本信息
	OperationSimplifiedChineseNameUpdateLogicViewBasicInfo string = "修改逻辑视图基本信息"
	// 修改逻辑视图字段信息
	OperationSimplifiedChineseNameUpdateLogicViewFieldInfo string = "修改逻辑视图字段信息"
	// 删除逻辑视图
	OperationSimplifiedChineseNameDeleteLogicView string = "删除逻辑视图"
	// 扫描数据源
	OperationSimplifiedChineseNameScanDataSource string = "扫描数据源"
	// 上线逻辑视图
	OperationSimplifiedChineseNameOnlineLogicView string = "上线逻辑视图"
	// 下线逻辑视图
	OperationSimplifiedChineseNameOfflineLogicView string = "下线逻辑视图"
	// 发布逻辑视图
	OperationSimplifiedChineseNamePublishLogicView string = "发布逻辑视图"
)

// operationSimplifiedChineseNameMap 定义 Operation 与中文简体名称的映射关系
var operationSimplifiedChineseNameMap = map[Operation]string{
	// 生成接口
	OperationGenerateAPI: OperationSimplifiedChineseNameGenerateAPI,
	// 注册接口
	OperationRegisterAPI: OperationSimplifiedChineseNameRegisterAPI,
	// 修改接口
	OperationUpdateAPI: OperationSimplifiedChineseNameUpdateAPI,
	// 设置接口权限
	OperationSetAPIAuthorization: OperationSimplifiedChineseNameSetAPIAuthorization,
	// 发布接口
	OperationPublicAPI: OperationSimplifiedChineseNamePublicAPI,
	// 删除接口
	OperationDeleteAPI: OperationSimplifiedChineseNameDeleteAPI,
	// 查看接口调用信息
	OperationGetAPIAuthInfo: OperationSimplifiedChineseNameGetAPIAuthInfo,
	// 创建数据下载任务
	OperationCreateDataDownloadTask: OperationSimplifiedChineseNameCreateDataDownloadTask,
	// 删除数据下载任务
	OperationDeleteDataDownloadTask: OperationSimplifiedChineseNameDeleteDataDownloadTask,
	// 下载数据
	OperationDataDownload: OperationSimplifiedChineseNameDataDownload,
	// 创建维度模型
	OperationCreateDimensionModel: OperationSimplifiedChineseNameCreateDimensionModel,
	// 修改维度模型基本信息
	OperationUpdateDimensionModelBasicInfo: OperationSimplifiedChineseNameUpdateDimensionModelBasicInfo,
	// 修改维度模型配置信息
	OperationUpdateDimensionModelConfigInfo: OperationSimplifiedChineseNameUpdateDimensionModelConfigInfo,
	// 删除维度模型
	OperationDeleteDimensionModel: OperationSimplifiedChineseNameDeleteDimensionModel,
	// 创建指标
	OperationCreateIndicator: OperationSimplifiedChineseNameCreateIndicator,
	// 编辑指标
	OperationUpdateIndicator: OperationSimplifiedChineseNameUpdateIndicator,
	// 删除指标
	OperationDeleteIndicator: OperationSimplifiedChineseNameDeleteIndicator,
	// 查看指标数据
	OperationQueryIndicatorResult: OperationSimplifiedChineseNameQueryIndicatorResult,
	// 新建逻辑视图
	OperationCreateLogicView: OperationSimplifiedChineseNameCreateLogicView,
	// 修改逻辑视图基本信息
	OperationUpdateLogicViewBasicInfo: OperationSimplifiedChineseNameUpdateLogicViewBasicInfo,
	// 修改逻辑视图字段信息
	OperationUpdateLogicViewFieldInfo: OperationSimplifiedChineseNameUpdateLogicViewFieldInfo,
	// 删除逻辑视图
	OperationDeleteLogicView: OperationSimplifiedChineseNameDeleteLogicView,
	// 扫描数据源
	OperationScanDataSource: OperationSimplifiedChineseNameScanDataSource,
	// 上线逻辑视图
	OperationOnlineLogicView: OperationSimplifiedChineseNameOnlineLogicView,
	// 下线逻辑视图
	OperationOfflineLogicView: OperationSimplifiedChineseNameOfflineLogicView,
	// 发布逻辑视图
	OperationPublishLogicView: OperationSimplifiedChineseNamePublishLogicView,
}

func (o Operation) SimplifiedChineseName() string {
	n, ok := operationSimplifiedChineseNameMap[o]
	if !ok {
		return OperationSimplifiedChineseNameUnknown
	}
	return n
}

const (
	// 管理日志
	AuditTypeManagement AuditType = "Management"
	// 操作日志
	AuditTypeOperation AuditType = "Operation"
)

// 定义审计日志类型 AuditType 与操作类型 Operation 之间的映射关系
type operationAndAuditTypeBinding struct {
	operation Operation
	auditType AuditType
}

// 定义审计日志类型 AuditType 与操作类型 Operation 之间的映射关系
var operationAndAuditTypeBindings = []operationAndAuditTypeBinding{
	// 生成接口
	{operation: OperationGenerateAPI, auditType: AuditTypeManagement},
	// 注册接口
	{operation: OperationRegisterAPI, auditType: AuditTypeManagement},
	// 修改接口
	{operation: OperationUpdateAPI, auditType: AuditTypeManagement},
	// 设置接口权限
	{operation: OperationSetAPIAuthorization, auditType: AuditTypeOperation},
	// 发布接口
	{operation: OperationPublicAPI, auditType: AuditTypeManagement},
	// 删除接口
	{operation: OperationDeleteAPI, auditType: AuditTypeManagement},
	// 查看接口调用信息
	{operation: OperationGetAPIAuthInfo, auditType: AuditTypeOperation},

	// 创建数据下载任务
	{operation: OperationCreateDataDownloadTask, auditType: AuditTypeOperation},
	// 删除数据下载任务
	{operation: OperationDeleteDataDownloadTask, auditType: AuditTypeOperation},
	// 下载数据
	{operation: OperationDataDownload, auditType: AuditTypeOperation},

	// 创建维度模型
	{operation: OperationCreateDimensionModel, auditType: AuditTypeManagement},
	// 编辑维度模型基本信息
	{operation: OperationUpdateDimensionModelBasicInfo, auditType: AuditTypeManagement},
	// 编辑维度模型配置信息
	{operation: OperationUpdateDimensionModelConfigInfo, auditType: AuditTypeManagement},
	// 删除维度模型
	{operation: OperationDeleteDimensionModel, auditType: AuditTypeManagement},

	// 创建指标
	{operation: OperationCreateIndicator, auditType: AuditTypeManagement},
	// 编辑指标
	{operation: OperationUpdateIndicator, auditType: AuditTypeManagement},
	// 删除指标
	{operation: OperationDeleteIndicator, auditType: AuditTypeManagement},
	// 查询指标结果
	{operation: OperationQueryIndicatorResult, auditType: AuditTypeOperation},

	// 新建逻辑视图
	{operation: OperationCreateLogicView, auditType: AuditTypeManagement},
	// 修改逻辑视图基本信息
	{operation: OperationUpdateLogicViewBasicInfo, auditType: AuditTypeManagement},
	// 修改逻辑视图字段信息
	{operation: OperationUpdateLogicViewFieldInfo, auditType: AuditTypeManagement},
	// 删除逻辑视图
	{operation: OperationDeleteLogicView, auditType: AuditTypeManagement},
	// 扫描数据源
	{operation: OperationScanDataSource, auditType: AuditTypeManagement},
	// 上线逻辑视图
	{operation: OperationOnlineLogicView, auditType: AuditTypeManagement},
	// 下线逻辑视图
	{operation: OperationOfflineLogicView, auditType: AuditTypeManagement},
	// 发布逻辑视图
	{operation: OperationPublishLogicView, auditType: AuditTypeManagement},
}

// 过滤属于指定审计日志类型 AuditType 的操作 Operation 列表
func FilterOperationsByAuditType(in []Operation, t AuditType) (out []Operation) {
	return sets.List(sets.New(in...).Intersection(sets.New(OperationsForAuditType(t)...)))
}

// 返回属于指定审计日志类型 AuditType 的操作 Operation 列表
func OperationsForAuditType(t AuditType) (operations []Operation) {
	for _, b := range operationAndAuditTypeBindings {
		if b.auditType != t {
			continue
		}
		operations = append(operations, b.operation)
	}
	return
}
