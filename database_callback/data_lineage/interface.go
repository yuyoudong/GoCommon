package data_lineage

import (
	"context"
)

// MessageSender 发送消息的，一般是MQ，抽象成接口，以防各个项目不同的MQ实现
// 各个项目的实现应该将topic隐藏其中
type MessageSender interface {
	Send(body []byte) error
}

type LineageOption interface {
	Create(ctx context.Context, fetcher InfoFetcher) ([]any, error)
	Update(ctx context.Context, fetcher InfoFetcher) (any, error)
	Delete(ctx context.Context, fetcher InfoFetcher) (any, error)
}

// InfoFetcher 信息查询接口，每个项目自定义实现
type InfoFetcher interface {
	GetTableInfo(ctx context.Context, id string) (*TableInfo, error)
	GetDepartmentInfo(ctx context.Context, id string) (*DepartmentInfo, error)
	GetInfoSystem(ctx context.Context, id string) (*InfoSystemInfo, error)
	GetUserInfo(ctx context.Context, id string) (*UserInfo, error)
	GetDatasourceInfo(ctx context.Context, id string) (*DataSources, error)
}
