package data_lineage

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/database_callback"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/metadata_manage"

	"context"
)

//采用http方式发送血缘的方法

type DataLineageSender struct {
	linageDriven metadata_manage.Driven
}

func NewMessageSender(linageDriven metadata_manage.Driven) MessageSender {
	return &DataLineageSender{
		linageDriven: linageDriven,
	}
}

func (d DataLineageSender) Send(ctx context.Context, body any) error {
	return d.linageDriven.SendLineage(ctx, body)
}

func NewDataLineageCallback(s MessageSender, f InfoFetcher) database_callback.DataLineageCallback {
	return NewLineageSender(s, f)
}
