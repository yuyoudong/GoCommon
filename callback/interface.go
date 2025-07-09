package callback

import (
	grpc_data_application_service_register "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/data_application_service/register"
	grpc_data_catalog_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/data_catalog/v1"
	grpc_task_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/task_center/v1"
)

type Interface interface {
	TaskCenterV1() grpc_task_center_v1.Interface
	DataCatalogV1() grpc_data_catalog_v1.Interface
	DataApplicationServiceV1() grpc_data_application_service_register.Interface
}
