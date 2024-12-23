package rest

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/business_grooming"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_application_service"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_catalog"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_view"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/indicator_management"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/label"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/scene_analysis"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/standardization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/virtual_engine"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/workflow"
)

type Service struct {
	BusinessGrooming       business_grooming.Driven
	ConfigurationCenter    configuration_center.Driven
	DataApplicationService data_application_service.Driven
	DataCatalog            data_catalog.Driven
	DataSubject            data_catalog.Driven
	DataView               data_view.Driven
	IndicatorManagement    indicator_management.Driven
	MetadataManagement     metadata_manage.Driven
	SceneAnalysis          scene_analysis.SceneAnalysisDriven
	Standardization        standardization.Driven
	Workflow               workflow.WorkflowDriven
	VirtualEngine          virtual_engine.Driven
	Hydra                  hydra.Hydra
	BasicBigDataService    label.Driven
}
