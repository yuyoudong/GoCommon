package database_callback

import "gorm.io/gorm"

type Register interface {
	RegisterCallback(db *gorm.DB)
}

type EntityChangeCallback Register
type DataLineageCallback Register

type Callbacks struct {
	db          *gorm.DB
	entitChange EntityChangeCallback
	dataLineage DataLineageCallback
}

func NewCallback(db *gorm.DB, e EntityChangeCallback, d DataLineageCallback) *Callbacks {
	return &Callbacks{
		db:          db,
		entitChange: e,
		dataLineage: d,
	}
}

func (c *Callbacks) Registers() {
	c.dataLineage.RegisterCallback(c.db)
	c.entitChange.RegisterCallback(c.db)
}
