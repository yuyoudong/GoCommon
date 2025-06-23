package GoCommon

import (
	middlewareImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/trace"
	// "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/workflow"
	"github.com/google/wire"
)

// Set 所有的依赖全部放一起，最省心的
var Set = wire.NewSet(
	// workflow.NewWorkflow,
	middlewareImpl.NewMiddleware,
	rest.Set,
	trace.NewOtelHttpClient,
)
