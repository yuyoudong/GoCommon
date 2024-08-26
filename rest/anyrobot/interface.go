package anyrobot

import (
	uniqueryV1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/anyrobot/uniquery/v1"
)

type Interface interface {
	UniqueryV1() uniqueryV1.Interface
}
