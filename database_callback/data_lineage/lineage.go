package data_lineage

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/database_callback"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util"
	"encoding/json"
	"fmt"
	"github.com/samber/lo"
	"gorm.io/gorm"
	"log"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	LineageEntityTypeTable     string = "table"     //血缘的数据表实体类
	LineageEntityTypeField     string = "column"    //血缘的数据表字段
	LineageEntityTypeIndicator string = "indicator" // //血缘的指标
)

const (
	TableTypeFormView  = "form-view"
	TableTypeDataTable = "data-table"
)

const (
	ContentTypeLineage          = "lineage"
	ContentTypeSQL              = "sql"
	LineageCacheRefreshInterval = int64(3600)
	LineageCommitWaitInterval   = 5 * time.Second
)

const (
	ChangeOptionCreate = "insert"
	ChangeOptionUpdate = "update"
	ChangeOptionDelete = "delete"
)

// Processor 数据查询补充，发送接口，外部需要实现的唯一接口
type Processor interface {
	//QueryByID  根据ID查询出需要发送的对象, opt 是需要的具体的操作
	QueryByID(ctx context.Context, model CallbackModel, opt string) (any, error)
	//GetByRawSQL 根据给定的SQL语句查询出具体的对象
	GetByRawSQL(ctx context.Context, modelName string, sql string) ([]any, error)
	//Send 发送对象将对象发送到指定地方，可以使用MQ，可以使用http
	Send(ctx context.Context, body any) error
}

// CallbackModel 血缘监控作识别的对象
type CallbackModel interface {
	//EntityName 返回实体名称l, 格式是图谱
	EntityName() string
	//UniqueID  返回能唯一标识该对象的ID
	UniqueID() string
	//TableName  返回对象所在的表的名称
	TableName() string
}

// LineageCallback 变更消息发送处理逻辑
type LineageCallback struct {
	processor       Processor
	stage           map[string]*StageModel
	lock            *sync.RWMutex
	lastRefreshTime int64
}

type StageModel struct {
	ID         string
	CreateTime int64
	Models     []any
}

func NewLineageCallback(p Processor) database_callback.DataLineageCallback {
	return &LineageCallback{
		processor:       p,
		stage:           make(map[string]*StageModel),
		lock:            &sync.RWMutex{},
		lastRefreshTime: time.Now().Unix(),
	}
}

func (c *LineageCallback) needRefresh() bool {
	return time.Now().Unix()-c.lastRefreshTime > LineageCacheRefreshInterval
}

func (c *LineageCallback) refresh() {
	now := time.Now().Unix()
	for _, s := range c.stage {
		if now-s.CreateTime > LineageCacheRefreshInterval {
			c.delete(s.ID)
		}
	}
}

func (c *LineageCallback) delete(id string) {
	c.lock.Lock()
	delete(c.stage, id)
	c.lock.Unlock()
}

func (c *LineageCallback) Cut(id string) []any {
	stageMode, ok := c.stage[id]
	if !ok {
		return nil
	}
	c.delete(id)
	if c.needRefresh() {
		go c.refresh()
	}
	return stageMode.Models
}

func (c *LineageCallback) content(ctx context.Context, model any, option string) (*Content, error) {
	lineageOpt, ok := model.(CallbackModel)
	if !ok {
		return nil, fmt.Errorf("this is not a lineage model")
	}
	if lineageOpt.UniqueID() == "" {
		return nil, fmt.Errorf("this is not a valid lineage model")
	}
	d, err := c.processor.QueryByID(ctx, lineageOpt, option)
	if err != nil {
		fmt.Printf("queryByID: error %v\n", err)
		return nil, err
	}
	return &Content{
		Type:      option,
		ClassName: lineageOpt.EntityName(),
		Entities:  []any{d},
	}, nil
}

func (c *LineageCallback) StageDeleteEntity(ctx context.Context, db *gorm.DB) {
	// gorm的使用主要有下面的几种方式：
	//1. model, models
	if db.Statement.ReflectValue.Kind() == reflect.Slice {
		for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
			value := db.Statement.ReflectValue.Index(0)
			c.stageModel(value.Interface())
		}
	} else {
		c.stageModel(db.Statement.Model)
	}

	//2. raw SQL
	sql := db.Statement.ToSQL(func(tx *gorm.DB) *gorm.DB { return db })
	if sql == "" {
		return
	}
	tableName := ""
	if db.Statement != nil && db.Statement.Schema != nil {
		tableName = db.Statement.Schema.Table
	}
	if tableName == "" {
		fmt.Printf("invalid schema in statement, can not find table name")
		return
	}
	models, err := c.processor.GetByRawSQL(ctx, tableName, toQuerySQL(sql))
	if err != nil {
		fmt.Printf("query error %v", err.Error())
		return
	}
	stageObj := &StageModel{
		ID:         fmt.Sprintf("%p", db.Statement),
		CreateTime: time.Now().Unix(),
		Models:     models,
	}
	c.stage[stageObj.ID] = stageObj
}

func (c *LineageCallback) SendDeleteEntity(ctx context.Context, db *gorm.DB) {
	if db.Statement.ReflectValue.Kind() == reflect.Slice {
		for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
			value := db.Statement.ReflectValue.Index(0)
			c.sendStage(ctx, value.Interface())
		}
	} else {
		c.sendStage(ctx, db.Statement.Model)
	}
	//使用statement的指针取出model
	models := c.Cut(fmt.Sprintf("%p", db.Statement))
	if len(models) <= 0 {
		return
	}
	c.SendModels(ctx, ChangeOptionDelete, models...)
}

func (c *LineageCallback) sendStage(ctx context.Context, model any) {
	lineageOpt, ok := model.(CallbackModel)
	if !ok {
		fmt.Printf("this is not a lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	if lineageOpt.UniqueID() == "" {
		fmt.Printf("this is not a valid lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	key := util.MD5(lineageOpt.UniqueID())
	models := c.Cut(key)
	if len(models) <= 0 {
		fmt.Printf("this is not a valid lineage model key :%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	c.SendModels(ctx, ChangeOptionDelete, models...)
}

func (c *LineageCallback) stageModel(model any) {
	lineageOpt, ok := model.(CallbackModel)
	if !ok {
		fmt.Printf("this is not a lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	if lineageOpt.UniqueID() == "" {
		fmt.Printf("this is not a valid lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	stageObj := &StageModel{
		ID:         lineageOpt.UniqueID(),
		CreateTime: time.Now().Unix(),
		Models:     []any{model},
	}
	c.stage[stageObj.ID] = stageObj
}

func (c *LineageCallback) SendModels(ctx context.Context, option string, models ...any) {
	time.Sleep(LineageCommitWaitInterval)
	for _, model := range models {
		c.send(ctx, option, model)
	}
}

func (c *LineageCallback) Send(ctx context.Context, option string, model any) {
	time.Sleep(LineageCommitWaitInterval)
	c.send(ctx, option, model)
}

// Send  发送血缘数据
func (c *LineageCallback) send(ctx context.Context, option string, model any) {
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

	data, err := c.content(ctx, model, option)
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
	if err := c.processor.Send(ctx, msg); err != nil {
		fmt.Printf("lineage send %s\n error %v\n", string(lo.T2(json.Marshal(msg)).A), err.Error())
	} else {
		fmt.Printf("lineage send :%s\n", string(lo.T2(json.Marshal(msg)).A))
	}
}

func toQuerySQL(sql string) string {
	if sql == "" {
		return ""
	}
	deleteReg, _ := regexp.Compile("(?i)^DELETE\\b")  //匹配以DELETE开头的SQL语句的DELETE ，不区分大小写
	updateReg1, _ := regexp.Compile("(?i)^UPDATE\\b") //匹配以UPDATE开头的SQL语句的UPDATE ，不区分大小写
	updateReg2, _ := regexp.Compile("(?i)UPDATE\\s+.*?(\\bSET\\s+.*?)(?:\\s+WHERE\\s+.*|$)")

	//DELETE 正则替换
	if strings.HasPrefix(strings.ToLower(sql), "delete ") {
		return deleteReg.ReplaceAllString(sql, "SELECT  * ")
	}

	//UPDATE软删除
	if strings.HasPrefix(strings.ToLower(sql), "update ") {
		//替换掉UPDATE
		sql = updateReg2.ReplaceAllStringFunc(sql, func(s string) string {
			subMatches := updateReg2.FindStringSubmatch(s)
			if len(subMatches) > 0 {
				return strings.ReplaceAll(sql, subMatches[1], "")
			}
			return s
		})
		return updateReg1.ReplaceAllString(sql, "SELECT * FROM ")
	}
	return ""
}
