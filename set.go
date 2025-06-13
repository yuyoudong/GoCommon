package GoCommon

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	middlewareImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest"
	auth_service_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/auth-service/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/trace"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/workflow"
	"github.com/google/wire"
)

// Set 所有的依赖全部放一起，最省心的
var Set = wire.NewSet(
	access_control.NewClient,
	workflow.NewWorkflow,
	auth_service_v1.NewBaseClient,
	middlewareImpl.NewMiddleware,
	rest.Set,
	trace.NewOtelHttpClient,
)
