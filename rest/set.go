package rest

import (
	metadata_manage_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage/impl"
	"github.com/google/wire"
)

var Set = wire.NewSet(
	metadata_manage_impl.NewDrivenImpl,
)
