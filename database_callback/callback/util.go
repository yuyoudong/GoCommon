package callback

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/samber/lo"
	"gorm.io/gorm"
	"reflect"
	"regexp"
	"strings"
)

func StatementID(s *gorm.Statement) string {
	return fmt.Sprintf("%p", s)
}

// 支持从update，delete 语句到select 语句
func toSelectSQL(sql string) string {
	op := sqlOperation(sql)
	if op == ChangeOptionDelete {
		return delete2select(sql)
	}
	if op == ChangeOptionUpdate {
		return update2select(sql)
	}
	return ""
}

// update2select 单纯的更新操作
func update2select(sql string) string {
	if sql == "" {
		return ""
	}
	updateReg1, _ := regexp.Compile("(?i)^UPDATE\\b") //匹配以UPDATE开头的SQL语句的UPDATE ，不区分大小写
	updateReg2, _ := regexp.Compile("(?i)UPDATE\\s+.*?(\\bSET\\s+.*?)(?:\\s+WHERE\\s+.*|$)")

	//替换掉UPDATE的条件
	sql = updateReg2.ReplaceAllStringFunc(sql, func(s string) string {
		subMatches := updateReg2.FindStringSubmatch(s)
		if len(subMatches) > 0 {
			return strings.ReplaceAll(sql, subMatches[1], "")
		}
		return s
	})
	return updateReg1.ReplaceAllString(sql, "SELECT * FROM ")
}

// delete2select 删除语句改查询语句，条件是where条件中不带 delete_at=0 的过滤条件
func delete2select(sql string) string {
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

func IsValidCallbackModel(model any) (CallbackModel, bool) {
	object, ok := isCallbackModel(model)
	if !ok {
		return object, ok
	}
	if object.UniqueID() == "" || object.UniqueID() == "0" {
		fmt.Errorf("this callback model has a empty uniqueID: %v", printModel(model))
		return object, false
	}
	return object, ok
}

func isCallbackModel(model any) (CallbackModel, bool) {
	if model == nil {
		fmt.Printf("this is not a empty callback model:%s\n", printModel(model))
		return nil, false
	}
	lineageOpt, ok := model.(CallbackModel)
	if ok {
		return lineageOpt, true
	}
	//如果不是，尝试下面的几种情况
	mv := reflect.ValueOf(model)
	mt := reflect.TypeOf(model)
	if mv.Kind() == reflect.Struct {
		emptyModel, ok := (reflect.New(mt).Interface()).(CallbackModel)
		if ok {
			return setPointerValue(model, emptyModel)
		}
	}
	for mv.Kind() == reflect.Pointer {
		if mv.Kind() == reflect.Pointer {
			obj := mv.Interface()
			object, ok := obj.(CallbackModel)
			if ok {
				return object, true
			}
		}
		if mv.Kind() == reflect.Struct {
			emptyModel, ok := (reflect.New(mt).Interface()).(CallbackModel)
			if ok {
				return setPointerValue(model, emptyModel)
			}
		}
		//如果到了struct，那就真的不是了，放弃吧
		if mv.Kind() == reflect.Struct {
			break
		}
		mv = mv.Elem()
	}
	fmt.Printf("this is not a callback model:%s\n", printModel(model))
	return nil, false
}

func setPointerValue(obj any, emptyModel CallbackModel) (CallbackModel, bool) {
	bts, _ := json.Marshal(obj)
	if err := json.Unmarshal(bts, &emptyModel); err != nil {
		return emptyModel, false
	}
	return emptyModel, true
}

func printModel(model any) string {
	return string(lo.T2(json.Marshal(model)).A)
}

func sqlOperation(sql string) string {
	lowerSQL := strings.ToLower(sql)
	if strings.HasPrefix(lowerSQL, "delete") {
		return ChangeOptionDelete
	}
	if strings.HasPrefix(lowerSQL, "update") {
		updateReg, _ := regexp.Compile("set\\s+.*?delete_at")
		if updateReg.Match([]byte(sql)) {
			return ChangeOptionDelete
		}
		return ChangeOptionUpdate
	}
	if strings.HasPrefix(lowerSQL, "insert") {
		return ChangeOptionCreate
	}
	return ChangeOptionSelect
}

func extractTableNameFromSQL(sql string) string {
	// 它假设表名紧跟在"FROM"（对于DELETE）或操作之后（对于INSERT/UPDATE），并且没有别名或复杂的子查询
	re := regexp.MustCompile(`(?i)(?:FROM|INSERT INTO|UPDATE) (\w+)`)
	matches := re.FindAllStringSubmatch(sql, -1)

	var tableNames []string
	for _, match := range matches {
		if len(match) > 1 {
			tableNames = append(tableNames, match[1])
		}
	}
	return tableNames[0]
}

func extractTableName(sql string, db *gorm.DB) string {
	if db.Statement != nil && db.Statement.Schema != nil {
		if db.Statement.Schema.Table != "" {
			return db.Statement.Table
		}
	}
	return extractTableNameFromSQL(sql)
}

func queryFromSQL(ctx context.Context, db *gorm.DB, sql string) ([]any, error) {
	ds := make([]map[string]any, 0)
	if err := db.WithContext(ctx).Raw(sql).Scan(&ds).Error; err != nil {
		return nil, err
	}
	results := make([]any, 0)
	for _, d := range ds {
		results = append(results, d)
	}
	return results, nil
}

func IsTx(db *gorm.DB) bool {
	_, ok := db.Statement.ConnPool.(*sql.Tx)
	return ok
}
