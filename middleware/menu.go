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

const (
	MdDataAssetManage                     = "md-data-asset-manage"                      // 数据资产管理
	MdDataGet                             = "md-data-get"                               // 数据获取
	MdDataProcess                         = "md-data-process"                           // 数据处理
	MdDataUnderstand                      = "md-data-understand"                        // 数据理解
	MdDataService                         = "md-data-service"                           // 数据务
	MdOperationWorkOrder                  = "md-operation-work-order"                   // 运营工单
	MdProvince                            = "md-province"                               // 省直达专区
	MdPlatform                            = "md-platform"                               // 平台管理
	MdPersonalCenter                      = "md-personal-center"                        // 个人中心
	PersonalCenter                        = "personal-center"                           // 个人中心
	DrmbHome                              = "drmb-home"                                 // 首页
	DataAssetOverview                     = "dataAssetOverview"                         // 数据资产概览
	AssetMonitor                          = "assetMonitor"                              // 数据资产监测
	DataReliabilityEvaluation             = "dataReliabilityEvaluation"                 // 数据可信度评估
	ResourceBlacklist                     = "resourceBlacklist"                         // 资源负面清单
	DataAssessment                        = "dataAssessment"                            // 数据考核评价
	DepartmentAssessment                  = "departmentAssessment"                      // 部门考核
	DepartmentAssessmentOverview          = "departmentAssessmentOverview"              // 部门数据考核概览
	DepartmentAssessmentTarget            = "departmentAssessmentTarget"                // 部门考核目标
	DepartmentAssessmentPlan              = "departmentAssessmentPlan"                  // 部门考核计划
	OperationAssessment                   = "operationAssessment"                       // 运营考核
	OperationAssessmentOverview           = "operationAssessmentOverview"               // 运营考核概览
	OperationAssessmentTarget             = "operationAssessmentTarget"                 // 运营考核目标
	OperationAssessmentPlan               = "operationAssessmentPlan"                   // 运营考核计划
	SystemOperationEvaluate               = "systemOperationEvaluate"                   // 系统运行评价
	DataGetOverview                       = "dataGetOverview"                           // 数据获取概览
	AggregationManage                     = "aggregationManage"                         // 数 据归集管理
	CollectionPlan                        = "collectionPlan"                            // 数据归集计划
	CollectionPlanAudit                   = "collectionPlanAudit"                       // 归集计划审核
	AggregationOrder                      = "aggregationOrder"                          // 数据归集工单
	AggregationOrderAudit                 = "aggregationOrderAudit"                     // 归集工单审核
	InvestigationReport                   = "investigationReport"                       // 调研报告
	InvestigationReportAudit              = "investigationReportAudit"                  // 调研报告审核
	DataCollectionValueEvaluation         = "dataCollectionValueEvaluation"             // 数据价值评估
	AggregationList                       = "aggregationList"                           // 数据归集清单
	AggregationListAudit                  = "aggregationListAudit"                      // 归集清单审核
	DataResourceManagement                = "dataResourceManagement"                    // 数据资源管理
	DatasheetView                         = "datasheetView"                             // 库表
	InterfaceServiceMgt                   = "interfaceServiceMgt"                       // 接口服务管理
	DataServiceOverview                   = "dataServiceOverview"                       // 接 口服务概览
	DataServiceList                       = "dataServiceList"                           // 接口
	InterfaceServiceFeedback              = "interfaceServiceFeedback"                  // 接口服务反馈
	DataFileManagement                    = "dataFileManagement"                        // 文件管理
	DataFileList                          = "dataFileList"                              // 文件
	FileAudit                             = "fileAudit"                                 // 文件审核
	DataFileDetail                        = "dataFileDetail"                            // 文件详情
	DatasheetViewDetail                   = "datasheetViewDetail"                       // 详情
	ApiServiceDetail                      = "apiServiceDetail"                          // 详情
	CreateDataService                     = "createDataService"                         // 服务生成
	CreateDataServiceRegistry             = "createDataServiceRegistry"                 // 服务注册
	ResourceCatalog                       = "resourceCatalog"                           // 资源目录管理
	DataContent                           = "dataContent"                               // 信息资源目录管理
	InfoCatlgOverview                     = "infoCatlgOverview"                         // 信息资源目录概览
	InfoCatlgList                         = "infoCatlgList"                             // 信息资源目录
	InfoCatlgAudit                        = "infoCatlgAudit"                            // 信息资源目录审核
	InfoCatlgDetail                       = "infoCatlgDetail"                           // 信息资源目录详情
	EditInfoCatlg                         = "editInfoCatlg"                             // 新增信息资源目录目录
	DataResourceCatalog                   = "dataResourceCatalog"                       // 数据资源目录管理
	DataResourceCatalogOverview           = "dataResourceCatalogOverview"               // 数据资源目录概览
	ResourceDirList                       = "resourceDirList"                           // 数据资源目录
	ResourceDirAudit                      = "resourceDirAudit"                          // 数据资源目录审核
	DataCatalogFeedback                   = "dataCatalogFeedback"                       // 目录反馈
	DirContent                            = "dirContent"                                // 目录内容
	AddResourcesDirList                   = "addResourcesDirList"                       // 新增目录
	ImportResourcesDir                    = "importResourcesDir"                        // 导入
	ElectronicLicenseDirectory            = "electronicLicenseDirectory"                // 电子证照目录
	CategoryManage                        = "categoryManage"                            // 目录分类管理
	OpenCatalog                           = "openCatalog"                               // 开放目录管理
	OpenCatalogOverview                   = "openCatalogOverview"                       // 开放目录概览
	OpenCatalogList                       = "openCatalogList"                           // 开放目录
	OpenCatlgAudit                        = "openCatlgAudit"                            // 开放目录审核
	BusinessMatters                       = "businessMatters"                           // 业务事项管理
	FrontMachineMgt                       = "frontMachineMgt"                           // 前置机管理
	FrontMachineOverview                  = "frontMachineOverview"                      // 前置机概览
	FrontMachineApply                     = "frontMachineApply"                         // 前置机申请
	FrontMachineAudit                     = "frontMachineAudit"                         // 前置机审核
	FrontMachineAllocate                  = "frontMachineAllocate"                      // 前置机分配
	FrontMachineSign                      = "frontMachineSign"                          // 签收前置机
	CreateFrontMachineApply               = "createFrontMachineApply"                   // 新建前置机申请
	FrontMachineApplyDetails              = "frontMachineApplyDetails"                  // 前置机申请详情
	FrontMachineAllocateDetails           = "frontMachineAllocateDetails"               // 分配前置机详情
	AllocateFrontMachine                  = "allocateFrontMachine"                      // 分配前置机
	DataProcessOverview                   = "dataProcessOverview"                       // 数据处理概览
	ProcessingManage                      = "processingManage"                          // 数据处理管理
	ProcessingPlan                        = "processingPlan"                            // 数据处理计划
	ProcessingPlanAudit                   = "processingPlanAudit"                       // 处理计划审核
	StandardOrderList                     = "standardOrderList"                         // 标准化工单
	StandardOrderAudit                    = "standardOrderAudit"                        // 标准化工单审核
	QualityExamineWorkOrder               = "qualityExamineWorkOrder"                   // 质量检测工单
	QualityExamineWorkOrderAudit          = "qualityExamineWorkOrderAudit"              // 检测工单审核
	DataQualityTemplate                   = "dataQualityTemplate"                       // 数据质量检测模板
	DataProcessFusionWorkOrder            = "dataProcessFusionWorkOrder"                // 数据融合工单
	FusionOrderAudit                      = "fusionOrderAudit"                          // 融合工单审核
	DataQualityManage                     = "dataQualityManage"                         // 数据质量
	DataQualityReport                     = "dataQualityReport"                         // 数据质量报告
	DataQualityWorkOrder                  = "dataQualityWorkOrder"                      // 数据质量整改
	DataQualityWorkOrderProcessing        = "dataQualityWorkOrderProcessing"            // 质量整改处理
	DataQualityWorkOrderAudit             = "dataQualityWorkOrderAudit"                 // 质量整改审核
	TenantApply                           = "tenantApply"                               // 租户申请管理
	TenantApplyList                       = "tenantApplyList"                           // 租户申请清单
	TenantApplyAudit                      = "tenantApplyAudit"                          // 租户申请审核
	DataUnderstandOverview                = "dataUnderstandOverview"                    // 数据理 解概览
	ComprehensionManage                   = "comprehensionManage"                       // 数据理解管理
	ComprehensionPlan                     = "comprehensionPlan"                         // 数据理解计划
	ComprehensionPlanAudit                = "comprehensionPlanAudit"                    // 理解计划审核
	ComprehensionOrder                    = "comprehensionOrder"                        // 数据理解工单
	ComprehensionOrderAudit               = "comprehensionOrderAudit"                   // 理解工单审核
	ComprehensionOrderTask                = "comprehensionOrderTask"                    // 理解工单任务
	ComprehensionReportAudit              = "comprehensionReportAudit"                  // 理解报告审核
	DataComprehensionReport               = "dataComprehensionReport"                   // 数据理解报告
	DataComprehensionContent              = "dataComprehensionContent"                  // 数据理解报告
	DataUnderstandTemplate                = "dataUnderstandTemplate"                    // 数据理解模板
	DemandOverview                        = "demandOverview"                            // 数据资源需求概览
	CityDemand                            = "cityDemand"                                // 数据供需对接
	CityDemandApply                       = "CityDemandApply"                           // 需求申请清单
	CityDemandAnalysis                    = "CityDemandAnalysis"                        // 需求分析
	CityDemandConfirm                     = "CityDemandConfirm"                         // 需求资源确认
	CityDemandAudit                       = "CityDemandAudit"                           // 需求审核
	CitySharing                           = "citySharing"                               // 本市州共享申请
	CitySharingShareApply                 = "citySharingShareApply"                     // 共享申报
	CitySharingApplyAnalysis              = "citySharingApplyAnalysis"                  // 共享申请分析
	CitySharingAnalysisImprove            = "citySharingAnalysisImprove"                // 分析完善
	CitySharingAnalysisConfirm            = "citySharingAnalysisConfirm"                // 分析结论确认
	CitySharingImplement                  = "citySharingImplement"                      // 共享申请实施
	CitySharingImplementData              = "citySharingImplementData"                  // 数据资源实施
	CitySharingImplementPlan              = "citySharingImplementPlan"                  // 实施方案确认
	CitySharingImplementResult            = "citySharingImplementResult"                // 实施成果确认
	CitySharingAudit                      = "citySharingAudit"                          // 共享申请审核
	CitySharingAuditDeclare               = "citySharingAuditDeclare"                   // 申报审核
	CitySharingAuditAnalysis              = "citySharingAuditAnalysis"                  // 分析结论审核
	CitySharingAuditDataProvider          = "citySharingAuditDataProvider"              // 数据提供方审核
	CitySharingFeedback                   = "citySharingFeedback"                       // 数据使用成效反馈
	CitySharingFeedbackStart              = "citySharingFeedbackStart"                  // 发起成效反馈
	CitySharingFeedbackHandle             = "citySharingFeedbackHandle"                 // 处理成效反馈
	CitySharingFeedbackAudit              = "citySharingFeedbackAudit"                  // 成效反馈审核
	DataAnalysis                          = "dataAnalysis"                              // 数据分析需求
	DataAnalysisApplyList                 = "dataAnalysisApplyList"                     // 需求申请清单
	DataAnalysisPlan                      = "dataAnalysisPlan"                          // 需求分析方案
	DataAnalysisImprove                   = "dataAnalysisImprove"                       // 分完善
	DataAnalysisConfirm                   = "dataAnalysisConfirm"                       // 分析结论确认
	DataAnalysisImplement                 = "dataAnalysisImplement"                     // 需求分析实施
	DataAnalysisImplementData             = "dataAnalysisImplementData"                 // 数据资源实施
	DataAnalysisImplementResult           = "dataAnalysisImplementResult"               // 分析成果确认
	DataAnalysisResultOutbound            = "dataAnalysisResultOutbound"                // 分析成果出库
	DataAnalysisAudit                     = "dataAnalysisAudit"                         // 需求分析审核
	DataAnalysisAuditDeclare              = "dataAnalysisAuditDeclare"                  // 申报审核
	DataAnalysisAuditAnalysis             = "dataAnalysisAuditAnalysis"                 // 分析结论审核
	DataAnalysisAuditOutbound             = "dataAnalysisAuditOutbound"                 // 分析成果出库审核
	DataAnalysisFeedback                  = "dataAnalysisFeedback"                      // 数据使用成效反馈
	DataAnalysisFeedbackStart             = "dataAnalysisFeedbackStart"                 // 发起成效反馈
	DataAnalysisFeedbackHandle            = "dataAnalysisFeedbackHandle"                // 处理成效反馈
	DataAnalysisFeedbackAudit             = "dataAnalysisFeedbackAudit"                 // 成效反馈审核
	DataAnalysisCatalog                   = "dataAnalysisCatalog"                       // 分析成果编目
	DataAnalysisCatalogData               = "dataAnalysisCatalogData"                   // 数据资源编目
	DataAnalysisPush                      = "dataAnalysisPush"                          // 数据资源推送
	DataAnalysisPushConfirm               = "dataAnalysisPushConfirm"                   // 数据推送确认
	DataAnalysisApply                     = "dataAnalysisApply"                         // 数据需求申报
	DataPush                              = "dataPush"                                  // 数据推送
	DataPushOverview                      = "dataPushOverview"                          // 数据推送概览
	DataPushManage                        = "dataPushManage"                            // 数据推送管理
	DataPushAudit                         = "dataPushAudit"                             // 数据推送审核
	DataPushMonitor                       = "dataPushMonitor"                           // 数据推送监控
	DataPushDrawer                        = "dataPushDrawer"                            // 数据推送
	DataSandbox                           = "dataSandbox"                               // 数据沙箱
	DataSandboxList                       = "dataSandboxList"                           // 数据沙箱清单
	DataSandboxAudit                      = "dataSandboxAudit"                          // 数据沙箱审核
	DataSandboxImplement                  = "dataSandboxImplement"                      // 数据沙箱实施
	DataSandboxSpace                      = "dataSandboxSpace"                          // 数据沙箱空间
	DataSandboxLog                        = "dataSandboxLog"                            // 数据 沙箱日志
	DataServiceManage                     = "dataServiceManage"                         // 数据服务管理
	DataServiceManageOwnerRegister        = "dataServiceManageOwnerRegister"            // 负责人注册
	DataServiceManageOrgRegister          = "dataServiceManageOrgRegister"              // 机构注册
	GatewayAppMgt                         = "gatewayAppMgt"                             // 网关应用管理
	AppRegister                           = "appRegister"                               // 应用注册
	SystemRegister                        = "systemRegister"                            // 系统注册
	DataServiceManageSystemAccess         = "dataServiceManageSystemAccess"             // 系统接入
	DataServiceManageServiceMonitor       = "dataServiceManageServiceMonitor"           // 服务监控
	ProjectInfo                           = "projectInfo"                               // 项目管理
	WorkOrderTask                         = "workOrderTask"                             // 任务管理
	WorkFlow                              = "workFlow"                                  // 工作流程管理
	AddressBookManagement                 = "AddressBookManagement"                     // 通讯录管理
	FirmList                              = "firmList"                                  // 厂商名录管理
	GeneralConfig                         = "GeneralConfig"                             // 通用配置
	CodingRuleConfig                      = "codingRuleConfig"                          // 编码生成规则
	BusinSystem                           = "businSystem"                               // 信息系统
	MessageSet                            = "messageSet"                                // 消息设置
	IntegralConfigPage                    = "IntegralConfigPage"                        // 积分规则配置
	DataCatalogConnect                    = "dataCatalogConnect"                        // 数据目录对接
	ResourceDirReport                     = "resourceDirReport"                         // 数据资源目录上报
	DirReportAudit                        = "dirReportAudit"                            // 目录上报审核
	DataResourceConnect                   = "dataResourceConnect"                       // 数据资源对接
	ResourceReport                        = "resourceReport"                            // 数据 资源上报
	ResourceReportAudit                   = "resourceReportAudit"                       // 资源上报审核
	ProvinceDemand                        = "provinceDemand"                            // 数据供需对接
	ProvinceDemandApplication             = "provinceDemandApplication"                 // 需求申请
	ProvinceDemandHall                    = "provinceDemandHall"                        // 需求大厅
	ProvinceDemandMgt                     = "provinceDemandMgt"                         // 需求处理
	ProvinceDemandAudit                   = "provinceDemandAudit"                       // 需求审核
	CreateRequirement                     = "createRequirement"                         // 新建需求
	CreateProvinceDemand                  = "createProvinceDemand"                      // 新建需求
	DemandProvinceDetails                 = "demandProvinceDetails"                     // 详情信息
	Analysis                              = "analysis"                                  // 需求分析
	ProvinceAnalysis                      = "provinceAnalysis"                          // 需求分析
	AnalysisConfirm                       = "analysisConfirm"                           // 分析确认
	Implement                             = "implement"                                 // 需求实施
	ProvinceImplement                     = "provinceImplement"                         // 需求实施
	ImplementAcceptance                   = "implementAcceptance"                       // 实施验收
	AnalysisRejectEditRequirement         = "analysisRejectEditRequirement"             // 分析驳回编辑需求
	RequirementConfirm                    = "requirementConfirm"                        // 需求确认
	RequirementDetails                    = "requirementDetails"                        // 详情信息
	RequirementAnalysis                   = "requirementAnalysis"                       // 需求分析
	ResourceSharing                       = "resourceSharing"                           // 数据共享对接
	ResourceSharingApply                  = "resourceSharingApply"                      // 资源申请
	ResourceSharingSubscribe              = "resourceSharingSubscribe"                  // 资源订阅
	ResourceSharingProcessed              = "resourceSharingProcessed"                  // 共享申请列表
	ResourceSharingAudit                  = "resourceSharingAudit"                      // 资源审核
	ResourceSharingApplyDrawer            = "resourceSharingApplyDrawer"                // 资源共享
	ObjectionMgt                          = "objectionMgt"                              // 数据异议对接
	ObjectionRaise                        = "objectionRaise"                            // 数据异议提出
	ObjectionHandle                       = "objectionHandle"                           // 数据异议处理
	ObjectionReview                       = "objectionReview"                           // 数据异议审核
	ApplicationCase                       = "applicationCase"                           // 应用创新对接
	CaseReport                            = "caseReport"                                // 应用案例上报
	ProvinceCase                          = "provinceCase"                              // 省级应用案例
	ApplicationCaseAudit                  = "applicationCaseAudit"                      // 应用案例审核
	CaseDetail                            = "caseDetail"                                // 应用案例详情
	EditCase                              = "editCase"                                  // 编辑应用案例
	ApplicationAuthProvince               = "applicationAuthProvince"                   // 应用系统对接
	ApplicationAuthManageProvince         = "applicationAuthManageProvince"             // 应用管理
	ApplicationAuthReport                 = "applicationAuthReport"                     // 应用系统上报
	ApplicationAuthReportAudit            = "applicationAuthReportAudit"                // 应用上报审核
	PortalHome                            = "portal-home"                               // 首页
	DataAssets                            = "data-assets"                               // 数据服务超市
	WorkZone                              = "work-zone"                                 // 工作专区
	Province1                             = "province1"                                 // 省直达专区1
	Province2                             = "province2"                                 // 省直达专区2
	PlatformService                       = "platform-service"                          // 平台服务
	ApplicationOverview                   = "application-overview"                      // 应用概览
	ContentManagement                     = "content-management"                        // 内容管理
	ContentManagementCarousel             = "content-management-carousel"               // 轮播图
	ContentManagementNewsDynamic          = "content-management-news-dynamic"           // 新闻动态
	NewsZone                              = "news-zone"                                 // 新闻动态
	ContentManagementPolicyBasis          = "content-management-policy-basis"           // 政策依据
	PolicyZone                            = "policy-zone"                               // 政策依据
	ContentManagementHelpCenter           = "content-management-help-center"            // 帮助中心
	ContentManagementExcellentCaseDisplay = "content-management-excellent-case-display" // 优秀案例展示
	ContentManagementWorkZone             = "content-management-work-zone"              // 工作专区
	ContentManagementPlatformService      = "content-management-platform-service"       // 平台服务
	HelpDocument                          = "help-document"                             // 帮助文档
	ServiceGuidance                       = "service-guidance"                          // 服务指引
	DataDemand                            = "data-demand"                               // 数据需求
	ProblemFeedback                       = "problem-feedback"                          // 问题反馈
	CognitiveSearch                       = "cognitive-search"                          // 认知搜索
	MdCa                                  = "md-ca"                                     // 业务认知应用平台
	BusinessHome                          = "business-home"                             // 首页
	Business                              = "business"                                  // 业务梳理
	Architure                             = "architure"                                 // 主干业务
	ArchitureAudit                        = "architureAudit"                            // 主干业务审核
	Domain                                = "domain"                                    // 业务模型
	BusinessModelAudit                    = "businessModelAudit"                        // 业务模型审核
	DataModel                             = "dataModel"                                 // 数据模型
	DataModelAudit                        = "dataModelAudit"                            // 数据模型审核
	Diagnosis                             = "diagnosis"                                 // 业务诊断
	DiagnosisAudit                        = "diagnosisAudit"                            // 业务诊断审核
	DiagnosisDetails                      = "diagnosisDetails"                          // 业务诊断
	Standards                             = "standards"                                 // 业务标准
	BusinessDomain                        = "businessDomain"                            // 业务对象
	BusinessArea                          = "businessArea"                              // 业务领域
	BusinessAreaAudit                     = "businessAreaAudit"                         // 业务领域审核
	DataManagement                        = "dataManagement"                            // 标 准管理
	File                                  = "file"                                      // 标准文件
	Dataelement                           = "dataelement"                               // 数据元
	Codetable                             = "codetable"                                 // 码表
	Coderules                             = "coderules"                                 // 编码规则
	FileManage                            = "fileManage"                                // 文件管理
	BusinessTagMgmt                       = "businessTagMgmt"                           // 业务标签管理
	BusinessTagClassify                   = "businessTagClassify"                       // 标签类型
	BusinessTagAuth                       = "businessTagAuth"                           // 标签授权
	BusinessTagAudit                      = "businessTagAudit"                          // 标签审核
	OperationWorkOrder                    = "operation-work-order"                      // 运营工单
	Project                               = "project"                                   // 项目管理
	WorkOrderInfo                         = "workOrderInfo"                             // 工单管理
	WorkOrderAudit                        = "workOrderAudit"                            // 工单审核
	Task                                  = "task"                                      // 任务管理
	AssemblyLineConfig                    = "assemblyLineConfig"                        // 工作流程理
	WorkOrderTemplate                     = "workOrderTemplate"                         // 工单模板管理
	SystemConfig                          = "systemConfig"                              // 系统管理
	BusinessDomainLevel                   = "businessDomainLevel"                       // 业务层级
	BusinessArchitecture                  = "businessArchitecture"                      // 组织架构
	UserRole                              = "userRole"                                  // 角色管理
	UserManagement                        = "UserManagement"                            // 用户管理
	FlowCenter                            = "flowCenter"                                // 审核管理
	WorkflowManage                        = "workflowManage"                            // 审核流程模板
	WorkflowManageAuditor                 = "workflowManageAuditor"                     // 审核员匹配规则模板
	Policy                                = "policy"                                    // 审核策略
	ApplicationAuth                       = "applicationAuth"                           // 集成应用管理
	ApplicationAuthManage                 = "applicationAuthManage"                     // 应用管理
	ApplicationAuthAudit                  = "applicationAuthAudit"                      // 应用审核
	MetadaViewDetail                      = "metadaViewDetail"                          // 元数据管理详情
	MetadataViewGraph                     = "metadataViewGraph"                         // 元数据管理编辑视图
	ProjectContent                        = "projectContent"                            // 项目看板
	CoreBusiness                          = "coreBusiness"                              // 业务模型
	CoreIndicator                         = "coreIndicator"                             // 业务指标
	CoreData                              = "coreData"                                  // 数据模型模型
	CompleteWorkOrderTask                 = "complete-work-order-task"                  // 我的工单任务
	CompleteTask                          = "complete-task"                             // 执行任务
	DataDevelopment                       = "dataDevelopment"                           // 数据开发
	DataProcess                           = "dataProcess"                               // 数据加工
	Workflow                              = "workflow"                                  // 工作流
	IndicorDevelopment                    = "indicorDevelopment"                        // 指标开发
	DataSynchronization                   = "dataSynchronization"                       // 指标管理
	Drawio                                = "drawio"                                    // 业务流程
	SceneGraph                            = "sceneGraph"                                // 编辑场景
	CheckingConfigGraph                   = "checkingConfigGraph"                       // 编辑校核
	DatatViewDetail                       = "datatViewDetail"                           // 详情
	DimensionGraph                        = "dimensionGraph"                            // 编辑模型
	MdCd                                  = "md-cd"                                     // 业务认知分析平台
	SceneAnalysis                         = "sceneAnalysis"                             // 场景分析
	DwhDataAuth                           = "dwhDataAuth"                               // 数仓数据权限申请
	DwhDataAuthApply                      = "dwhDataAuthApply"                          // 库表权限申请
	DwhDataAuthAudit                      = "dwhDataAuthAudit"                          // 权限申请审核
	DataChecking                          = "dataChecking"                              // 数据校核
	DataCheckingManage                    = "dataCheckingManage"                        // 校核数据管理
	ThemeModelDirManage                   = "themeModelDirManage"                       // 主题模型目录管理
	DataDirManage                         = "dataDirManage"                             // 数据目录管理
	CheckingConfig                        = "checkingConfig"                            // 校核配置
	CheckingTask                          = "checkingTask"                              // 校核任务
	DataProduct                           = "dataProduct"                               // 数据应用
	IntelligentQAEdit                     = "intelligentQAEdit"                         // 数据应用编辑
	IntelligentQADialog                   = "intelligentQADialog"                       // 数据应用详情
	IntelligentQAAuthorization            = "intelligentQAAuthorization"                // 数据应用授权
	BusinessIndicatorManage               = "businessIndicatorManage"                   // 指标管理
	BusinessIndicatorManageDetail         = "businessIndicatorManageDetail"             // 详情
	BusinessIndicatorManageEdit           = "businessIndicatorManageEdit"               // 编辑
	BusinessIndicatorManageGraph          = "businessIndicatorManageGraph"              // 指管理
	DataOperationStatistics               = "dataOperationStatistics"                   // 业务分析数据统计
	DataQueryStatistics                   = "dataQueryStatistics"                       // 数据查询统计
	DataCheckingStatistics                = "dataCheckingStatistics"                    // 数据校核统计
	DataAssociationStatistics             = "dataAssociationStatistics"                 // 数据据联统计
	DimensionalModel                      = "dimensionalModel"                          // 维度模型
	DimensionModel                        = "dimensionModel"                            // 维度模型管理
	ModelManage                           = "modelManage"                               // 模型管理
	MetaModelManage                       = "metaModelManage"                           // 元模型
	ThemeModelManage                      = "themeModelManage"                          // 主题模型
	SpecialModelManage                    = "specialModelManage"                        // 即时关联管理
	TagManagementForModel                 = "tagManagementForModel"                     // 标签关联推荐
	ModelLevelManagement                  = "modelLevelManagement"                      // 模型密级管理
	DataLevelManage                       = "dataLevelManage"                           // 数据安全管理
	SensitiveDataWhiteList                = "sensitiveDataWhiteList"                    // 敏感数据白名单
	PrivacyDataProtection                 = "privacyDataProtection"                     // 隐私数据保护
	DesensitizationRules                  = "desensitizationRules"                      // 脱敏算法
	RecognitionAlgorithmConfig            = "recognitionAlgorithmConfig"                // 算法模版
	DataClassificationTag                 = "dataClassificationTag"                     // 数据密级
	DefineObj                             = "defineObj"                                 // 编辑识别规则
	AssetAccess                           = "assetAccess"                               // 授权管理
	SystemConfigManage                    = "systemConfigManage"                        // 系统配置
	DepartmentManage                      = "departmentManage"                          // 部门管理
	UserManage                            = "userManage"                                // 用户管理
	DataSource                            = "DataSource"                                // 数据源管理
	AuditCenter                           = "audit-center"                              // 日志安全审计
	LoginLog                              = "loginLog"                                  // 登录日志
	OperationLog                          = "operationLog"                              // 操作日志
	TaskRunLog                            = "taskRunLog"                                // 任务运行日志
	DataDictionary                        = "dataDictionary"                            // 字典管理
	MenuManage                            = "menuManage"                                // 菜单管理
)
