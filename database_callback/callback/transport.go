package callback

import (
	"context"
	"fmt"
	"time"
)

const (
	LineageCommitWaitInterval = 5 * time.Second
)

type Transporter struct {
	stageCache *StageCache
	rs         map[string][]Transport
}

func NewTransporter() Transporter {
	return Transporter{
		rs:         make(map[string][]Transport),
		stageCache: NewStageCache(),
	}
}

func (t *Transporter) HasRegistered(name string) bool {
	_, ok := t.rs[name]
	return ok
}

func (t *Transporter) Register(name string, rs ...Transport) {
	t.rs[name] = append(t.rs[name], rs...)
}

// Handle 处理下数据，发送
func (t *Transporter) Handle(r *Record) {
	models := make([]any, 0)
	//获取model
	if r.OrmMethod == ChangeOptionDelete {
		if r.OrmMethod == ChangePositionAfter {
			models = t.stageCache.Cut(r.StatementID)
		} else {
			models = r.modelsFormBean()
		}
	} else {
		if r.OrmMethod == ChangeOptionRaw {
			models = r.modelsFormSQL()
		} else {
			models = r.modelsFormBean()
		}
	}
	if len(models) <= 0 {
		return
	}
	//如果是删除操作和raw操作，先stage再send
	if r.needStage() {
		t.stageCache.Set(r.StatementID, models)
		return
	}
	t.Send(context.Background(), r, models...)
}

func (t *Transporter) Send(ctx context.Context, r *Record, models ...any) {
	ts := t.rs[r.TableName]
	for _, transport := range ts {
		for _, model := range models {
			//send on model
			msg, err := content(ctx, transport, r, model)
			if err != nil {
				fmt.Printf("query callback model error,%v\n", err)
				return
			}
			timestamp := time.Now().UnixNano()
			fmt.Printf("%v: %s: callback mode send :%s\n", timestamp, transport.Name(), printModel(msg))
			err = transport.Send(ctx, msg)
			if err != nil {
				fmt.Printf("%v:  %s:  callback mode send error %v\n", timestamp, transport.Name(), err.Error())
			}
		}
	}
}

func content(ctx context.Context, transport Transport, r *Record, model any) (c *EntityMsgMessage, err error) {
	var data any
	if r.hasProcessed() {
		data = model
	} else {
		lineageOpt, ok := IsValidCallbackModel(model)
		if !ok {
			return nil, fmt.Errorf("this is not a callback model: %v", printModel(model))
		}
		switch r.Operation {
		case ChangeOptionCreate:
			data, err = transport.Create(ctx, lineageOpt)
		case ChangeOptionUpdate:
			data, err = transport.Update(ctx, lineageOpt)
		case ChangeOptionDelete:
			data, err = transport.Delete(ctx, lineageOpt)
		}
		if err != nil {
			fmt.Printf("query callback mode: error %v\n", err.Error())
		}
		//加工失败也将数据发送过去，接收方应该合理过滤数据
		data = model
	}

	return &EntityMsgMessage{
		Header: EntityMsgMessageHeader{},
		Payload: EntityMsgMessagePayload{
			Type: transport.Name(),
			Content: Content{
				ClassName: transport.ClassName(r.TableName),
				Type:      r.Operation,
				TableName: r.TableName,
				Entities:  []any{data},
				UpdatedAt: r.UpdatedAt,
			},
		},
	}, nil
}
