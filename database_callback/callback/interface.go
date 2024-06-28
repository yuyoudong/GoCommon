package callback

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type Transport interface {
	Name() string                             //介绍下这个transport什么名称
	Action                                    //action的实现，新增，更新吗，删除
	Send(ctx context.Context, body any) error //发送消息的方式
	ClassName(tableName string) string        //根据表名查询出重命名的名称

}

type Action interface {
	Create(ctx context.Context, model CallbackModel) (any, error)
	Update(ctx context.Context, model CallbackModel) (any, error)
	Delete(ctx context.Context, model CallbackModel) (any, error)
}

type CallbackModel interface {
	TableName() string
	UniqueID() string
	UniqueKey() string
}

type EntityMsgMessage struct {
	Header  EntityMsgMessageHeader  `json:"header"`
	Payload EntityMsgMessagePayload `json:"payload"`
}
type EntityMsgMessageHeader struct{}

type EntityMsgMessagePayload struct {
	Type    string  `json:"type"`    //模块类型，什么模块的，lineage， 只能推荐
	Content Content `json:"content"` //具体的内容
}

type Content struct {
	Type      string    `json:"type"`       //实体变更的类型  ： create update delete
	ClassName string    `json:"class_name"` //重命名的实体名称,例如： table field indicator
	TableName string    `json:"table_name"` //实体所在的表名称
	Entities  []any     `json:"entities"`   //携带的数据
	UpdatedAt time.Time `json:"updated_at"` //操作的时间
}

func genSelect(model CallbackModel) string {
	return fmt.Sprintf("select * from %s where %s = '%s'", model.TableName(), model.UniqueKey(), model.UniqueID())
}

type DefaultAction struct {
	db *gorm.DB
}

func NewDefaultAction(db *gorm.DB) DefaultAction {
	return DefaultAction{
		db: db,
	}
}

func (d DefaultAction) basicQuery(ctx context.Context, data CallbackModel) (any, error) {
	ds, err := queryFromSQL(ctx, d.db, genSelect(data))
	if err != nil {
		return nil, err
	}
	if len(ds) <= 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return ds[0], err
}

func (d DefaultAction) Create(ctx context.Context, data CallbackModel) (any, error) {
	return d.basicQuery(ctx, data)
}

func (d DefaultAction) Update(ctx context.Context, data CallbackModel) (any, error) {
	return d.basicQuery(ctx, data)
}

func (d DefaultAction) Delete(ctx context.Context, data CallbackModel) (any, error) {
	return d.basicQuery(ctx, data)
}
