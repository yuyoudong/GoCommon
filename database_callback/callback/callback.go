package callback

import (
	"fmt"
	"gorm.io/gorm"
	"runtime"
	"sync"
	"time"
)

const (
	ChangePositionBefore = "before"
	ChangePositionAfter  = "after"
)

const (
	ChangeOptionSelect = "select"
	ChangeOptionCreate = "insert"
	ChangeOptionUpdate = "update"
	ChangeOptionDelete = "delete"
	ChangeOptionRaw    = "raw"
)

const (
	ChanSize              = 10000 //暂存的记录总数
	MaxSubGoRoutineSize   = 10
	MaxCommitWaitInterval = 5
)

type DatabaseCallback struct {
	db          *gorm.DB
	transporter Transporter
	workerSize  int
	rc          chan *Record
	gc          chan int
	lock        *sync.RWMutex
}

func NewDatabaseCallback(db *gorm.DB) *DatabaseCallback {
	callback := &DatabaseCallback{
		db:          db,
		transporter: NewTransporter(),
		rc:          make(chan *Record, ChanSize),
		workerSize:  MaxSubGoRoutineSize,
		gc:          make(chan int, MaxSubGoRoutineSize),
		lock:        &sync.RWMutex{},
	}
	for i := 0; i < MaxSubGoRoutineSize; i++ {
		callback.gc <- i
	}
	callback.RegisterCallback()
	return callback
}

// RegisterCallback 注册回调
func (d *DatabaseCallback) RegisterCallback() {
	d.db.Callback().Create().After("gorm:create").Register("create_record:after_save", d.afterSave)
	d.db.Callback().Update().After("gorm:update").Register("update_record:after_update", d.afterUpdate)
	d.db.Callback().Delete().Before("gorm:delete").Register("delete_record:before_delete", d.beforeDelete)
	d.db.Callback().Delete().After("gorm:delete").Register("delete_record:after_delete", d.afterDelete)
	d.db.Callback().Raw().After("gorm:raw").Register("raw_record:after_raw", d.afterRaw)
}
func (d *DatabaseCallback) afterSave(client *gorm.DB) {
	d.Entry(client, ChangeOptionCreate, ChangePositionAfter)
}
func (d *DatabaseCallback) afterUpdate(client *gorm.DB) {
	d.Entry(client, ChangeOptionUpdate, ChangePositionAfter)
}
func (d *DatabaseCallback) beforeDelete(client *gorm.DB) {
	d.Entry(client, ChangeOptionDelete, ChangePositionBefore)
}
func (d *DatabaseCallback) afterDelete(client *gorm.DB) {
	d.Entry(client, ChangeOptionDelete, ChangePositionAfter)
}
func (d *DatabaseCallback) afterRaw(client *gorm.DB) {
	d.Entry(client, ChangeOptionRaw, ChangePositionAfter)
}

// Entry 所有的回调的入口，处理各种操作
func (d *DatabaseCallback) Entry(db *gorm.DB, operation, position string) {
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

	sql := db.Statement.ToSQL(func(tx *gorm.DB) *gorm.DB { return db })
	//如果使用的是raw  SQL，判断下是否是查询语句
	if operation == ChangeOptionRaw {
		if sqlOperation(sql) == ChangeOptionSelect {
			return
		}
	}
	//有错误的，也不必继续了
	if db.Statement.Error != nil {
		return
	}
	tableName := extractTableName(sql, db)
	//如果没有注册的，那也放弃
	if !d.transporter.HasRegistered(tableName) {
		fmt.Printf("not valid callback model %v \n", sql)
		return
	}
	record := &Record{
		db:          db,
		StatementID: StatementID(db.Statement),
		TableName:   tableName,
		IsTx:        IsTx(db),
		SQL:         sql,
		Dest:        db.Statement.Dest,
		Model:       db.Statement.Model,
		Value:       db.Statement.ReflectValue,
		OrmMethod:   operation,
		Operation:   sqlOperation(sql),
		Position:    position,
		UpdatedAt:   time.Now(),
	}
	go d.input(record)
}

func (d *DatabaseCallback) input(record *Record) {
	d.rc <- record
}

func (d *DatabaseCallback) Run() {
	for {
		select {
		case data, ok := <-d.rc:
			if !ok {
				fmt.Printf("close callback msg chan")
				return
			}
			// 如果这个是事务，投进去再等等，等事务提交了再发
			if data.IsTx && time.Now().Unix()-data.UpdatedAt.Unix() <= MaxCommitWaitInterval {
				d.input(data)
				continue
			}
			d.handle(data)
		}
	}
}

func (d *DatabaseCallback) handle(record *Record) {
	i := <-d.gc
	go func() {
		d.transporter.Handle(record)
		d.gc <- i
	}()
}

func (d *DatabaseCallback) Close() {
	close(d.rc)
}
