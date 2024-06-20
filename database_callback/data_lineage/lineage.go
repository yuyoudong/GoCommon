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
	LineageEntityTypeField     string = "field"     //血缘的数据表字段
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

// MessageSender 发送消息的，一般是MQ，抽象成接口，以防各个项目不同的MQ实现
// 各个项目的实现应该将topic隐藏其中
type MessageSender interface {
	Send(ctx context.Context, body any) error
}

// InfoFetcher 信息查询接口，每个项目自定义实现
type InfoFetcher interface { //判断是不是合法的model，返回布尔类型
	GetIndicatorInfo(ctx context.Context, id string) (*LineageIndicator, error) //查询指标信息，不需要的可以空实现
	GetTableInfo(ctx context.Context, id string) (*TableInfo, error)
	GetDepartmentInfo(ctx context.Context, id string) (*DepartmentInfo, error)
	GetInfoSystem(ctx context.Context, id string) (*InfoSystemInfo, error)
	GetUserInfo(ctx context.Context, id string) (*UserInfo, error)
	GetDatasourceInfo(ctx context.Context, id string) (*DataSource, error)
	GetByRawSQL(ctx context.Context, modelName string, sql string) ([]any, error)
}

// LineageOption 血缘监控的操作
type LineageOption interface {
	EntityName() string //返回实体名称
	Key() string
	Create(ctx context.Context, fetcher InfoFetcher) (any, error)
	Update(ctx context.Context, fetcher InfoFetcher) (any, error)
	Delete(ctx context.Context, fetcher InfoFetcher) (any, error)
}

type StageModel struct {
	ID         string
	CreateTime int64
	Models     []any
}

// LineageSender 变更消息发送处理逻辑
type LineageSender struct {
	sender          MessageSender
	fetcher         InfoFetcher
	stage           map[string]*StageModel
	lock            *sync.RWMutex
	lastRefreshTime int64
}

func NewLineageSender(s MessageSender, f InfoFetcher) database_callback.Register {
	return &LineageSender{
		sender:          s,
		fetcher:         f,
		stage:           make(map[string]*StageModel),
		lock:            &sync.RWMutex{},
		lastRefreshTime: time.Now().Unix(),
	}
}

func (c *LineageSender) needRefresh() bool {
	return time.Now().Unix()-c.lastRefreshTime > LineageCacheRefreshInterval
}

func (c *LineageSender) refresh() {
	now := time.Now().Unix()
	for _, s := range c.stage {
		if now-s.CreateTime > LineageCacheRefreshInterval {
			c.delete(s.ID)
		}
	}
}

func (c *LineageSender) delete(id string) {
	c.lock.Lock()
	delete(c.stage, id)
	c.lock.Unlock()
}

func (c *LineageSender) Cut(id string) []any {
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

func content(ctx context.Context, fetcher InfoFetcher, model any, option string) (*Content, error) {
	var ds []any
	var err error
	var d any

	lineageOpt, ok := model.(LineageOption)
	if !ok {
		return nil, fmt.Errorf("this is not a lineage model")
	}
	if lineageOpt.Key() == "" {
		return nil, fmt.Errorf("this is not a valid lineage model")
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

func (c *LineageSender) StageDeleteEntity(ctx context.Context, db *gorm.DB) {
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
	models, err := c.fetcher.GetByRawSQL(ctx, tableName, toQuerySQL(sql))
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

func (c *LineageSender) SendDeleteEntity(ctx context.Context, db *gorm.DB) {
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

func (c *LineageSender) sendStage(ctx context.Context, model any) {
	lineageOpt, ok := model.(LineageOption)
	if !ok {
		fmt.Printf("this is not a lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	if lineageOpt.Key() == "" {
		fmt.Printf("this is not a valid lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	key := util.MD5(lineageOpt.Key())
	models := c.Cut(key)
	if len(models) <= 0 {
		fmt.Printf("this is not a valid lineage model key :%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	c.SendModels(ctx, ChangeOptionDelete, models...)
}

func (c *LineageSender) stageModel(model any) {
	lineageOpt, ok := model.(LineageOption)
	if !ok {
		fmt.Printf("this is not a lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	if lineageOpt.Key() == "" {
		fmt.Printf("this is not a valid lineage model:%s\n", lo.T2(json.Marshal(model)).A)
		return
	}
	stageObj := &StageModel{
		ID:         lineageOpt.Key(),
		CreateTime: time.Now().Unix(),
		Models:     []any{model},
	}
	c.stage[stageObj.ID] = stageObj
}

func (c *LineageSender) SendModels(ctx context.Context, option string, models ...any) {
	time.Sleep(LineageCommitWaitInterval)
	for _, model := range models {
		c.send(ctx, option, model)
	}
}

func (c *LineageSender) Send(ctx context.Context, option string, model any) {
	time.Sleep(LineageCommitWaitInterval)
	c.send(ctx, option, model)
}

// Send  发送血缘数据
func (c *LineageSender) send(ctx context.Context, option string, model any) {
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
		fmt.Printf("lineage send %s\n error %v\n", string(lo.T2(json.Marshal(msg)).A), err.Error())
	} else {
		log.Printf("lineage send :%s\n", string(lo.T2(json.Marshal(msg)).A))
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
