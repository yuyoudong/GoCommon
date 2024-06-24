package data_lineage

import (
	"context"
	"gorm.io/gorm"
	"reflect"
)

type DataFetcher struct {
	TableName string
	vType     reflect.Type
	db        *gorm.DB
}

func (d *DataFetcher) receivers() (ds []any) {
	return
}

func (d *DataFetcher) GetByRawSQL(ctx context.Context, db *gorm.DB, sql string) ([]any, error) {
	return nil, nil
}
