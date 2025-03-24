package set

import (
	middlewareImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware/v1"
	sailor_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/af_sailor/impl"
	basic_bigdata_service "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/basic_bigdata_service/impl"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoUtils/httpclient"
	"github.com/google/wire"

	auth_service_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/auth-service/v1"
	business_grooming_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/business_grooming/impl"
	configuration_center_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center/impl"
	data_application_service_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_application_service/impl"
	data_catalog_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_catalog/impl"
	data_subject_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_subject/data_subject_impl"
	data_sync_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_sync/impl"
	data_view_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_view/impl"
	demand_management_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/demand_management/impl"
	hydra_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra/impl"
	indicator_management_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/indicator_management/impl"
	label_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/label/impl"
	metadata_manage_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage/impl"
	scene_analysis_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/scene_analysis/impl"
	standardization_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/standardization/impl"
	task_center "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/task_center/impl"
	virtual_engine_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/virtual_engine/impl"
	workflow_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/workflow/impl"
)

// Rest 所有rest服务的注入集合
var Rest = wire.NewSet(
	auth_service_v1.NewForBaseAndClient,
	metadata_manage_impl.NewDrivenImpl,
	indicator_management_impl.NewDrivenImpl,
	configuration_center_impl.NewConfigurationCenterDrivenByService,
	data_application_service_impl.NewDrivenImpl,
	data_view_impl.NewDataViewDriven,
	standardization_impl.NewDriven,
	data_catalog_impl.NewDrivenImpl,
	business_grooming_impl.NewDriven,
	data_subject_impl.NewDataViewDriven,
	scene_analysis_impl.NewSceneAnalysisDriven,
	workflow_impl.NewWorkflowDriven,
	virtual_engine_impl.NewDrivenImpl,
	hydra_impl.NewHydraByService,
	label_impl.NewBigDataDriven,
	sailor_impl.NewSailorDriven,
	data_sync_impl.NewDataSyncDriven,
	basic_bigdata_service.NewDriven,
	demand_management_impl.NewDemandManagementDriven,
)

// Common 囊括所有的注入, 保证冲突,  目前缺个审计日志，不好弄，
var Common = wire.NewSet(
	//rest  注入
	auth_service_v1.NewForBaseAndClient,
	metadata_manage_impl.NewDrivenImpl,
	indicator_management_impl.NewDrivenImpl,
	configuration_center_impl.NewConfigurationCenterDrivenByService,
	data_application_service_impl.NewDrivenImpl,
	data_view_impl.NewDataViewDriven,
	standardization_impl.NewDriven,
	data_catalog_impl.NewDrivenImpl,
	business_grooming_impl.NewDriven,
	data_subject_impl.NewDataViewDriven,
	scene_analysis_impl.NewSceneAnalysisDriven,
	workflow_impl.NewWorkflowDriven,
	virtual_engine_impl.NewDrivenImpl,
	hydra_impl.NewHydraByService,
	data_sync_impl.NewDataSyncDriven,
	// middleware  注入
	httpclient.NewMiddlewareHTTPClient,
	user_management.NewUserMgntByService,
	middlewareImpl.NewMiddleware,
	label_impl.NewBigDataDriven,
	sailor_impl.NewSailorDriven,
	task_center.NewDriven,
	demand_management_impl.NewDemandManagementDriven,
)
