package entity_change

import "gorm.io/gorm/schema"

type EntityGraphMap map[string][]string

type GormModel schema.Tabler

func NewEntityGraphMap() EntityGraphMap {
	return make(map[string][]string)
}

func (e EntityGraphMap) Record(ts []schema.Tabler, graphName string) {
	for _, t := range ts {
		e[t.TableName()] = append(e[t.TableName()], graphName)
	}
}
