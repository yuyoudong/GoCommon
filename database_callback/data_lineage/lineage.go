package data_lineage

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/database_callback"
	"encoding/json"
	"fmt"
	"github.com/samber/lo"
	"log"
	"runtime"
)

const (
	LineageEntityTypeTable     string = "table"     //血缘的数据表实体类
	LineageEntityTypeField     string = "field"     //血缘的数据表字段
	LineageEntityTypeIndicator string = "indicator" // //血缘的指标
)

const (
	TableTypeFormView  = "form-view"
	TableTypeDataTable = "data-table"
)

const (
	ContentTypeLineage = "lineage"
	ContentTypeSQL     = "sql"
)

const (
	ChangeOptionCreate = "create"
	ChangeOptionUpdate = "update"
	ChangeOptionDelete = "delete"
)

// MessageSender 发送消息的，一般是MQ，抽象成接口，以防各个项目不同的MQ实现
// 各个项目的实现应该将topic隐藏其中
type MessageSender interface {
	Send(ctx context.Context, body any) error
}

// InfoFetcher 信息查询接口，每个项目自定义实现
type InfoFetcher interface {
	GetIndicatorInfo(ctx context.Context, id string) (*LineageIndicator, error) //查询指标信息，不需要的可以空实现
	GetTableInfo(ctx context.Context, id string) (*TableInfo, error)
	GetDepartmentInfo(ctx context.Context, id string) (*DepartmentInfo, error)
	GetInfoSystem(ctx context.Context, id string) (*InfoSystemInfo, error)
	GetUserInfo(ctx context.Context, id string) (*UserInfo, error)
	GetDatasourceInfo(ctx context.Context, id string) (*DataSource, error)
}

// LineageOption 血缘监控的操作
type LineageOption interface {
	EntityName() string //返回实体名称
	Create(ctx context.Context, fetcher InfoFetcher) (any, error)
	Update(ctx context.Context, fetcher InfoFetcher) (any, error)
	Delete(ctx context.Context, fetcher InfoFetcher) (any, error)
}

// LineageSender 变更消息发送处理逻辑
type LineageSender struct {
	sender  MessageSender
	fetcher InfoFetcher
}

func NewLineageSender(s MessageSender, f InfoFetcher) database_callback.Register {
	return &LineageSender{
		sender:  s,
		fetcher: f,
	}
}

func content(ctx context.Context, fetcher InfoFetcher, model any, option string) (*Content, error) {
	var ds []any
	var err error
	var d any

	lineageOpt, ok := model.(LineageOption)
	if !ok {
		return nil, fmt.Errorf("this is not a lineage model")
	}
	switch option {
	case ChangeOptionCreate:
		d, err = lineageOpt.Create(ctx, fetcher)
	case ChangeOptionUpdate:
		d, err = lineageOpt.Update(ctx, fetcher)
	case ChangeOptionDelete:
		d, err = lineageOpt.Delete(ctx, fetcher)
	default:
		err = fmt.Errorf("invalid lineage %v option %v", lo.T2(json.Marshal(model)).A, option)
	}
	if err != nil {
		return nil, err
	}
	ds = append(ds, d)
	return &Content{
		Type:      option,
		ClassName: lineageOpt.EntityName(),
		Entities:  ds,
	}, nil
}

// Send  发送血缘数据
func (c *LineageSender) Send(ctx context.Context, model any, option string) {
	defer func() {
		if e := recover(); e != nil {
			if v, ok := e.(error); ok {
				fmt.Printf("remind error,%v\n", v)
			}
			buf := make([]byte, 1024*1024)
			buf = buf[:runtime.Stack(buf, false)]
			fmt.Printf("%s", buf)
		}
	}()

	data, err := content(ctx, c.fetcher, model, option)
	if err != nil {
		log.Printf("query lineage error,%v\n", err)
		return
	}

	msg := &EntityMsgMessage{
		Header: EntityMsgMessageHeader{},
		Payload: EntityMsgMessagePayload{
			Type:    ContentTypeLineage,
			Content: *data,
		},
	}
	if err := c.sender.Send(ctx, msg); err != nil {
		fmt.Printf("send entity change %v to kafka error %v", msg, err.Error())
	}
}

func (c *LineageSender) IsEmpty() bool {
	return false
}
