package database_callback

import "gorm.io/gorm"

type Register interface {
	RegisterCallback(db *gorm.DB)
}
