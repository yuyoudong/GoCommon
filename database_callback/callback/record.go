package callback

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/samber/lo"
	"gorm.io/gorm"
	"reflect"
	"time"
)

type Record struct {
	db          *gorm.DB
	StatementID string
	TableName   string
	SQL         string
	Model       any
	Value       reflect.Value
	OrmMethod   string // insert,update,delete,raw
	Operation   string // insert,update,delete
	Position    string // before, after
	UpdatedAt   time.Time
}

func (r *Record) needStage() bool {
	if r.OrmMethod == ChangeOptionDelete || r.OrmMethod == ChangeOptionRaw {
		return r.OrmMethod == ChangePositionBefore
	}
	return false
}

func (r *Record) modelsFormBean() []any {
	if r.Value.Kind() == reflect.Slice {
		var models []any
		for i := 0; i < r.Value.Len(); i++ {
			value := r.Value.Index(i)
			models = append(models, value.Interface())
		}
		return models
	}
	//如果是struct，处理成指针
	if r.Value.Kind() == reflect.Struct {
		return []any{r.Value.Interface()}
	}
	//按照gorm的create源代码，走到这里应该是错的类型，不存在指针类型的
	fmt.Printf("%v, is not a valid callback model", string(lo.T2(json.Marshal(r.Value.Interface())).A))
	return nil
}

func (r *Record) modelsFormSQL() []any {
	newSQL := toSelectSQL(r.SQL)
	if newSQL == "" || r.TableName == "" {
		fmt.Printf("can not find table name or invalid SQL from %v to %v,record: %v", r.SQL, newSQL, printModel(r))
		return nil
	}
	data, err := queryFromSQL(context.Background(), r.db, newSQL)
	if err != nil {
		fmt.Printf("SQL from %v to %v, query error %v", r.SQL, newSQL, err.Error())
		return nil
	}
	return []any{data}
}
