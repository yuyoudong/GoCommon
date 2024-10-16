package set

import (
	middlewareImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/middleware/v1"
	ccImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center/impl"
	deploywebservice "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/deploy_web_service"
	hydraImpl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/hydra/impl"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/user_management"
	"github.com/google/wire"
)

// Middleware 中间件的Set
var Middleware = wire.NewSet(
	hydraImpl.NewHydraByService,
	user_management.NewUserMgntByService,
	ccImpl.NewConfigurationCenterDrivenByService,
	deploywebservice.NewDeployWebServiceDriven,
	middlewareImpl.NewMiddleware,
)
