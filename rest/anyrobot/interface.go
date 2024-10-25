package anyrobot

import (
	dataModelV1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/anyrobot/data-model/v1"
	uniqueryV1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/anyrobot/uniquery/v1"
)

type Interface interface {
	DataModelV1() dataModelV1.Interface
	UniqueryV1() uniqueryV1.Interface
}
