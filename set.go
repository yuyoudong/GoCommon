package GoCommon

import (
	middlewareImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest"
	ccImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center/impl"
	hydraImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra/impl"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/trace"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/workflow"
	"github.com/google/wire"
)

// Set 所有的依赖全部放一起，最省心的
var Set = wire.NewSet(
	workflow.NewWorkflow,
	middlewareImpl.NewMiddleware,
	rest.Set,
	trace.NewOtelHttpClient,
)

// Middleware 中间件的Set
var Middleware = wire.NewSet(
	hydraImpl.NewHydraByService,
	user_management.NewUserMgntByService,
	ccImpl.NewConfigurationCenterDrivenByService,
	middlewareImpl.NewMiddleware,
)
