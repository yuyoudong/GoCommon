package middleware

import (
	auth_service "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/auth-service"
	"github.com/gin-gonic/gin"
)

type MenuResourceMarkerGenerator struct {
	HandlerGenerator HandlerGenerator
}

type HandlerGenerator func(string, ...string) gin.HandlerFunc

func (m *MenuResourceMarkerGenerator) Set(menu ...string) *MenuResourceMarker {
	return &MenuResourceMarker{
		HandlerGenerator: m.HandlerGenerator,
		MenuKeys:         menu,
	}
}

type MenuResourceMarker struct {
	HandlerGenerator HandlerGenerator
	MenuKeys         []string `json:"menu_keys"`
	Action           string   `json:"action"`
}

func (m *MenuResourceMarker) Create() gin.HandlerFunc {
	m.Action = auth_service.ActionCreate.String
	return m.HandlerGenerator(m.Action, m.MenuKeys...)
}

func (m *MenuResourceMarker) Update() gin.HandlerFunc {
	m.Action = auth_service.ActionUpdate.String
	return m.HandlerGenerator(m.Action, m.MenuKeys...)
}

func (m *MenuResourceMarker) Read() gin.HandlerFunc {
	m.Action = auth_service.ActionRead.String
	return m.HandlerGenerator(m.Action, m.MenuKeys...)
}

func (m *MenuResourceMarker) Delete() gin.HandlerFunc {
	m.Action = auth_service.ActionDelete.String
	return m.HandlerGenerator(m.Action, m.MenuKeys...)
}

func (m *MenuResourceMarker) Import() gin.HandlerFunc {
	m.Action = auth_service.ActionImport.String
	return m.HandlerGenerator(m.Action, m.MenuKeys...)
}

func (m *MenuResourceMarker) Offline() gin.HandlerFunc {
	m.Action = auth_service.ActionOffline.String
	return m.HandlerGenerator(m.Action, m.MenuKeys...)
}

// MenuConstants 菜单常量定义
const (
	MessageSet                     = "messageSet"                     // 消息设置
	GeneralConfig                  = "GeneralConfig"                  // 通用配置
	BusinessSystem                 = "businSystem"                    // 信息系统
	DataQualityWorkOrder           = "dataQualityWorkOrder"           // 质量整改单
	DefineObj                      = "defineObj"                      // 编辑定义
	DataViewDetail                 = "datatViewDetail"                // 库表详情
	ResourceDirAudit               = "resourceDirAudit"               // 目录审核
	DataCatalogFeedback            = "dataCatalogFeedback"            // 目录反馈
	DirContent                     = "dirContent"                     // 目录内容
	AssetAccess                    = "assetAccess"                    // 资源授权
	BusinessArchitectureIndex      = "businessArchitectureIndex"      // businessArchitectureIndex
	CodeTable                      = "codetable"                      // 码表
	MessageSetIndex                = "messageSetIndex"                // messageSetIndex
	WorkflowManage                 = "workflowManage"                 // 审核流程模板
	CodingRuleConfigIndex          = "codingRuleConfigIndex"          // codingRuleConfigIndex
	DataQualityWorkOrderAudit      = "dataQualityWorkOrderAudit"      // 整改审核
	PrivacyDataProtection          = "privacyDataProtection"          // 隐私数据保护
	DesensitizationRules           = "desensitizationRules"           // 脱敏算法
	DataClassificationTag          = "dataClassificationTag"          // 数据密级
	AddResourcesDirList            = "addResourcesDirList"            // 新增目录
	InterfaceServiceFeedback       = "interfaceServiceFeedback"       // 接口服务反馈
	CategoryManage                 = "categoryManage"                 // 类目管理
	DatasheetViewIndex             = "datasheetViewIndex"             // datasheetViewIndex
	DataServiceOverview            = "dataServiceOverview"            // 接口服务概览
	DataContent                    = "dataContent"                    // 数据资源目录
	RecognitionAlgorithmConfig     = "recognitionAlgorithmConfig"     // 算法模版
	InterfaceServiceMgt            = "interfaceServiceMgt"            // 接口服务
	DataQualityOverview            = "dataQualityOverview"            // 质量概览
	QualityExamineWorkOrder        = "qualityExamineWorkOrder"        // 质量检测工单
	FirmListIndex                  = "firmListIndex"                  // firmListIndex
	DataComprehension              = "dataComprehension"              // 数据理解
	CreateDataService              = "createDataService"              // 服务生成
	DataComprehensionContent       = "dataComprehensionContent"       // 理解报告详情
	DataQualityImprovement         = "dataQualityImprovement"         // 质量整改
	DataElement                    = "dataelement"                    // 数据元
	DatasheetView                  = "datasheetView"                  // 库表
	QualityExamineWorkOrderAudit   = "qualityExamineWorkOrderAudit"   // 检测工单审核
	DataDictionary                 = "dataDictionary"                 // 字典管理
	WorkflowManageAuditor          = "workflowManageAuditor"          // 审核员匹配规则模板
	File                           = "file"                           // 标准文件
	DataStandards                  = "dataStandards"                  // 数据标准
	BusinessDomainIndex            = "businessDomainIndex"            // businessDomainIndex
	ResourceDirList                = "resourceDirList"                // 目录管理
	BusinessArchitecture           = "businessArchitecture"           // 部门职责管理
	FirmList                       = "firmList"                       // 厂商名录管理
	DataDictionaryIndex            = "dataDictionaryIndex"            // dataDictionaryIndex
	DataAssetsIndex                = "data-assets-index"              // data-assets-index
	DataSource                     = "DataSource"                     // 数据源
	ApiServiceDetail               = "apiServiceDetail"               // 服务详情
	BusinessSystemIndex            = "businSystemIndex"               // businSystemIndex
	CodeRules                      = "coderules"                      // 编码规则
	DataQualityExamine             = "dataQualityExamine"             // 质量检测
	DataQualityWorkOrderProcessing = "dataQualityWorkOrderProcessing" // 整改处理
	FlowCenter                     = "flowCenter"                     // 审核管理
	ImportResourcesDir             = "importResourcesDir"             // 导入
	DataServiceList                = "dataServiceList"                // 接口服务开发
	CreateDataServiceRegistry      = "createDataServiceRegistry"      // 服务注册
	DataResourceCatalogOverview    = "dataResourceCatalogOverview"    // 目录概览
	DataQualityReport              = "dataQualityReport"              // 质量报告
	DataAssets                     = "data-assets"                    // 数据服务超市
	BusinessMatters                = "businessMatters"                // 业务事项
	ComprehensionReportAudit       = "comprehensionReportAudit"       // 理解报告审核
	AssetAccessIndex               = "assetAccessIndex"               // assetAccessIndex
	DataQualityTemplate            = "dataQualityTemplate"            // 质量规则
	GeneralConfigIndex             = "GeneralConfigIndex"             // GeneralConfigIndex
	InterfaceServiceLog            = "interfaceServiceLog"            // 接口服务日志
	DataComprehensionReport        = "dataComprehensionReport"        // 数据理解报告
	CategoryManageIndex            = "categoryManageIndex"            // categoryManageIndex
	CodingRuleConfig               = "codingRuleConfig"               // 编码生成规则
	Policy                         = "policy"                         // 审核策略
	BusinessDomain                 = "businessDomain"                 // 业务标准
)
