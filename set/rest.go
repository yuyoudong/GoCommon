package set

import (
	business_grooming_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/business_grooming/impl"
	configuration_center_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center/impl"
	data_application_service_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_application_service/impl"
	data_catalog_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_catalog/impl"
	data_view_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_view/impl"
	indicator_management_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/indicator_management/impl"
	metadata_manage_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage/impl"
	standardization_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/standardization/impl"
	"github.com/google/wire"
)

// Rest 所有rest服务的注入集合
var Rest = wire.NewSet(
	metadata_manage_impl.NewDrivenImpl,
	indicator_management_impl.NewDrivenImpl,
	configuration_center_impl.NewConfigurationCenterDrivenByService,
	data_application_service_impl.NewDrivenImpl,
	data_view_impl.NewDataViewDriven,
	standardization_impl.NewDriven,
	data_catalog_impl.NewDrivenImpl,
	business_grooming_impl.NewDriven,
)
