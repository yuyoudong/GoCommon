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
	IsTx        bool //是否是事务
	Value       reflect.Value
	Dest        any
	Model       any
	StatementID string
	TableName   string
	SQL         string
	OrmMethod   string // insert,update,delete,raw
	Operation   string // insert,update,delete
	Position    string // before, after
	fromSQL     bool
	UpdatedAt   time.Time
}

func (r *Record) needStage() bool {
	if r.OrmMethod == ChangeOptionDelete || r.OrmMethod == ChangeOptionRaw {
		return r.OrmMethod == ChangePositionBefore
	}
	return false
}

func (r *Record) hasProcessed() bool {
	return r.OrmMethod == ChangeOptionRaw || r.fromSQL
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
	//尝试从reflect_value寻找
	valueModel := r.Value.Interface()
	if _, valid := IsValidCallbackModel(r.Value.Interface()); valid {
		return []any{valueModel}
	}
	//尝试从dest寻找
	if _, valid := IsValidCallbackModel(r.Dest); valid {
		return []any{r.Dest}
	}
	//尝试从model寻找
	if _, valid := IsValidCallbackModel(r.Model); valid {
		return []any{r.Dest}
	}
	//从SQl中获取
	if r.Operation != ChangeOptionCreate {
		return r.modelsFormSQL()
	}
	//按照gorm的create源代码，走到这里应该是错的类型，不存在指针类型的
	fmt.Printf("%v, is not a valid callback model", string(lo.T2(json.Marshal(r.Value.Interface())).A))
	return []any{}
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
	r.fromSQL = true
	return data
}
