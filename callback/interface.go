package callback

import (
	grpc_task_center_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/callback/task_center/v1"
)

type Interface interface {
	TaskCenterV1() grpc_task_center_v1.Interface
}
