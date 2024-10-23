package v1

import (
	"github.com/mileusna/useragent"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/sets"
)

// BodyTypeResourceOperation 代表数据资源操作
const BodyTypeResourceOperation = "resource_operation"

// OperatorType 当前仅支持 OperatorAuthenticatedUser
const (
	OperatorAuthenticatedUser OperatorType = "authenticated_user"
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
// TODO: 补充逻辑视图、维度模型、指标相关 Operation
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
	// 编辑维度模型
	OperationUpdateDimensionModel Operation = "update_dimension_model"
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
	// 创建场景分析
	OperationCreateSceneAnalysis Operation = "create_scene_analysis"
	// 编辑场景分析元数据
	OperationEditSceneAnalysisMetadata Operation = "update_analysis_metadata"
	// 编辑场景分析画布
	OperationEditSceneAnalysisCanvas Operation = "update_analysis_canvas"
	// 删除场景分析
	OperationDeleteSceneAnalysis Operation = "delete_scene_analysis"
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
	OperationSimplifiedChineseNameCreateDataDownloadTask string = "创建数据下载任务"
	// 删除数据下载任务
	OperationSimplifiedChineseNameDeleteDataDownloadTask string = "删除数据下载任务"
	// 下载数据
	OperationSimplifiedChineseNameDataDownload string = "下载数据"
	// 创建维度模型
	OperationSimplifiedChineseNameCreateDimensionModel string = "创建维度模型"
	// 编辑维度模型
	OperationSimplifiedChineseNameUpdateDimensionModel string = "编辑维度模型"
	// 删除维度模型
	OperationSimplifiedChineseNameDeleteDimensionModel string = "删除维度模型"
	// 创建指标
	OperationSimplifiedChineseNameCreateIndicator string = "创建指标"
	// 编辑指标
	OperationSimplifiedChineseNameUpdateIndicator string = "编辑指标"
	// 删除指标
	OperationSimplifiedChineseNameDeleteIndicator string = "删除指标"
	// 查询指标结果
	OperationSimplifiedChineseNameQueryIndicatorResult string = "查询指标数据"
	// 创建场景分析
	OperationSimplifiedChineseNameCreateSceneAnalysis string = "创建场景分析"
	// 编辑场景分析元数据
	OperationSimplifiedChineseNameEditSceneAnalysisMetadata string = "编辑场景分析元数据"
	// 编辑场景分析画布
	OperationSimplifiedChineseNameEditSceneAnalysisCanvas string = "编辑场景分析画布"
	// 删除场景分析
	OperationSimplifiedChineseNameDeleteSceneAnalysis string = "删除场景分析"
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
	// 编辑维度模型
	OperationUpdateDimensionModel: OperationSimplifiedChineseNameUpdateDimensionModel,
	// 删除维度模型
	OperationDeleteDimensionModel: OperationSimplifiedChineseNameDeleteDimensionModel,
	// 创建指标
	OperationCreateIndicator: OperationSimplifiedChineseNameCreateIndicator,
	// 编辑指标
	OperationUpdateIndicator: OperationSimplifiedChineseNameUpdateIndicator,
	// 删除指标
	OperationDeleteIndicator: OperationSimplifiedChineseNameDeleteIndicator,
	// 查询指标结果
	OperationQueryIndicatorResult: OperationSimplifiedChineseNameQueryIndicatorResult,
	// 创建场景分析
	OperationCreateSceneAnalysis: OperationSimplifiedChineseNameCreateSceneAnalysis,
	// 编辑场景分析元数据
	OperationEditSceneAnalysisMetadata: OperationSimplifiedChineseNameEditSceneAnalysisMetadata,
	// 编辑场景分析画布
	OperationEditSceneAnalysisCanvas: OperationSimplifiedChineseNameEditSceneAnalysisCanvas,
	// 删除场景分析
	OperationDeleteSceneAnalysis: OperationSimplifiedChineseNameDeleteSceneAnalysis,
}

func (o Operation) SimplifiedChineseName() string {
	n, ok := operationSimplifiedChineseNameMap[o]
	if !ok {
		return OperationSimplifiedChineseNameUnknown
	}
	return n
}
