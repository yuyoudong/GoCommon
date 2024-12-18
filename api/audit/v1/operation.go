package v1

import "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util/sets"

// Operation 定义了可唯一标识的操作动作
type Operation string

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
	// 上线接口
	OperationUpAPI Operation = "up_api"
	// 下线接口
	OperationDownAPI Operation = "down_api"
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
	// 创建主题域分组
	OperationCreateSubjectDomainGroup Operation = "create_subject_domain_group"
	// 编辑主题域分组
	OperationUpdateSubjectDomainGroup Operation = "update_subject_domain_group"
	// 删除主题域分组
	OperationDeleteSubjectDomainGroup Operation = "delete_subject_domain_group"
	// 创建主题域
	OperationCreateSubjectDomain Operation = "create_subject_domain"
	// 编辑主题域
	OperationUpdateSubjectDomain Operation = "update_subject_domain"
	// 删除主题域
	OperationDeleteSubjectDomain Operation = "delete_subject_domain"
	// 创建业务对象
	OperationCreateBusinessObject Operation = "create_business_object"
	// 编辑业务对象
	OperationUpdateBusinessObject Operation = "update_business_object"
	// 删除业务对象
	OperationDeleteBusinessObject Operation = "delete_business_object"
	// 创建业务活动
	OperationCreateBusinessActivity Operation = "create_business_activity"
	// 编辑业务活动
	OperationUpdateBusinessActivity Operation = "update_business_activity"
	// 删除业务活动
	OperationDeleteBusinessActivity Operation = "delete_business_activity"
	// 创建逻辑实体
	OperationCreateLogicEntity Operation = "create_logic_entity"
	// 编辑逻辑实体
	OperationUpdateLogicEntity Operation = "update_logic_entity"
	// 删除逻辑实体
	OperationDeleteLogicEntity Operation = "delete_logic_entity"
	// 创建属性
	OperationCreateAttribute Operation = "create_attribute"
	// 编辑属性
	OperationUpdateAttribute Operation = "update_attribute"
	// 删除属性
	OperationDeleteAttribute Operation = "delete_attribute"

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
	// 上线接口
	OperationSimplifiedChineseNameUpAPI string = "上线接口"
	// 下线接口
	OperationSimplifiedChineseNameDownAPI string = "下线接口"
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
	// 上线接口
	OperationUpAPI: OperationSimplifiedChineseNameUpAPI,
	// 下线接口
	OperationDownAPI: OperationSimplifiedChineseNameDownAPI,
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
}

func (o Operation) SimplifiedChineseName() string {
	n, ok := operationSimplifiedChineseNameMap[o]
	if !ok {
		return OperationSimplifiedChineseNameUnknown
	}
	return n
}

// AuditType 代表审计日志的类型
type AuditType string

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
