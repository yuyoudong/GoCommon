package data_lineage

import (
	metadata_manage_impl "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage/impl"
	"github.com/google/wire"
)

//HttpSendSet 血缘使用http发送的set
//缺少metadata_manage的具体实现

var HttpSendSet = wire.NewSet(
	NewInfoFetcher,
	metadata_manage_impl.NewDrivenImpl,
	NewMessageSender,
	NewLineageSender,
	NewDataLineageCallback)
