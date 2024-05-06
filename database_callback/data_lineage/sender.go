package data_lineage

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/database_callback"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"log"
	"runtime"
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

type EntityMsgMessage struct {
	Header  EntityMsgMessageHeader  `json:"header"`
	Payload EntityMsgMessagePayload `json:"payload"`
}
type EntityMsgMessageHeader struct{}

type EntityMsgMessagePayload struct {
	Type    string  `json:"type" binding:"required,oneof="sql lineage"` //实体变更的类型
	Content Content `json:"content"`
}
type Content struct {
	Type     string `json:"type" binding:"required,oneof="create update delete"` //实体变更的类型
	Entities []any  `json:"entities"`
}

// ChangeSender 变更消息发送处理逻辑
type ChangeSender struct {
	sender  MessageSender
	fetcher InfoFetcher
}

func NewChangeSender(s MessageSender, f InfoFetcher) database_callback.Register {
	return &ChangeSender{
		sender:  s,
		fetcher: f,
	}
}

func content(ctx context.Context, db *gorm.DB, fetcher InfoFetcher, model any, option string) (*Content, error) {
	var ds []any
	var err error
	var d any

	lineageOpt, ok := model.(LineageOption)
	if !ok {
		return nil, fmt.Errorf("this is not a lineage model")
	}
	switch option {
	case ChangeOptionCreate:
		ds, err = lineageOpt.Create(ctx, db, fetcher)
	case ChangeOptionUpdate:
		d, err = lineageOpt.Update(ctx, db, fetcher)
		ds = append(ds, d)
	case ChangeOptionDelete:
		d, err = lineageOpt.Delete(ctx, db, fetcher)
		ds = append(ds, d)
	}
	if err != nil {
		return nil, err
	}
	return &Content{
		Type:     option,
		Entities: ds,
	}, nil
}

// Send  发送血缘数据
func (c *ChangeSender) Send(ctx context.Context, db *gorm.DB, model any, option string) {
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

	data, err := content(ctx, db, c.fetcher, model, option)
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
	bs, _ := json.Marshal(msg)
	if err := c.sender.Send(bs); err != nil {
		fmt.Printf("send entity change %v to kafka error %v", msg, err.Error())
	}
}
