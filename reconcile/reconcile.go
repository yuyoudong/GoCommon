package reconcile

import (
	"context"

	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
)

type Reconciler[T any] interface {
	Reconcile(context.Context, *meta_v1.WatchEventV2[T]) error
}
