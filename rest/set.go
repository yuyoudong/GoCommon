package rest

import (
	sailor_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/af_sailor/impl"
	configuration_center_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center/impl"
	data_application_service_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_application_service/impl"
	data_view_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_view/impl"
	demand_management_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/demand_management/impl"
	hydra_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra/impl"
	indicator_management_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/indicator_management/impl"
	label_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/label/impl"
	metadata_manage_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage/impl"
	points_management_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/points_management/impl"
	standardization_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/standardization/impl"
	task_center "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/task_center/impl"
	"github.com/google/wire"
)

// Set 所有rest服务的注入集合
var Set = wire.NewSet(
	metadata_manage_impl.NewDrivenImpl,
	indicator_management_impl.NewDrivenImpl,
	configuration_center_impl.NewConfigurationCenterDrivenByService,
	data_application_service_impl.NewDrivenImpl,
	data_view_impl.NewDataViewDriven,
	standardization_impl.NewDriven,
	hydra_impl.NewHydraByService,
	sailor_impl.NewSailorDriven,
	label_impl.NewBigDataDriven,
	task_center.NewDriven,
	points_management_impl.NewPointsEventPubRepoImpl,
	demand_management_impl.NewDemandManagementDriven,
)
