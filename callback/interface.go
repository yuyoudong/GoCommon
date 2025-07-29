package callback

import (
	grpc_asset_portal_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/asset_portal/v1"
	grpc_data_application_service_register "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/data_application_service/register"
	grpc_data_catalog_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/data_catalog/v1"
	grpc_task_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/task_center/v1"
)

type Interface interface {
	AssetPortalV1() grpc_asset_portal_v1.Interface
	TaskCenterV1() grpc_task_center_v1.Interface
	DataCatalogV1() grpc_data_catalog_v1.Interface
	UserServiceV1() grpc_data_application_service_register.Interface
}
