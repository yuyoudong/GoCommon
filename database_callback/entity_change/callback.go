package entity_change

import (
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"reflect"
)

// SendEntityCreateMsg 发送实体创建消息
func (c *ChangeSender) SendEntityCreateMsg(db *gorm.DB) {
	if db.Statement.ReflectValue.Kind() == reflect.Slice {
		value := db.Statement.ReflectValue.Index(0)
		entity, ok := value.Interface().(schema.Tabler)
		if ok {
			go c.Remind(entity, db.Statement.Schema.Name, ChangeOptionCreate)
		}
	}
	entity, ok := db.Statement.Model.(schema.Tabler)
	if ok {
		go c.Remind(entity, db.Statement.Schema.Name, ChangeOptionCreate)
	}
}

// SendEntityUpdateMsg 发送实体更新消息
func (c *ChangeSender) SendEntityUpdateMsg(db *gorm.DB) {
	entity, ok := db.Statement.Model.(schema.Tabler)
	if ok {
		go c.Remind(entity, db.Statement.Schema.Name, ChangeOptionUpdate)
	}
}

// SendEntityDeleteMsg 发送实体删除消息
func (c *ChangeSender) SendEntityDeleteMsg(db *gorm.DB) {
	entity, ok := db.Statement.Model.(schema.Tabler)
	if ok {
		go c.Remind(entity, db.Statement.Schema.Name, ChangeOptionDelete)
	}
}

// RegisterCallback 注册回调
func (c *ChangeSender) RegisterCallback(client *gorm.DB) {
	client.Callback().Create().Register("create_msg:after_save", c.SendEntityCreateMsg)
	client.Callback().Update().Register("update_msg:after_update", c.SendEntityUpdateMsg)
	client.Callback().Delete().Register("delete_msg:after_delete", c.SendEntityDeleteMsg)
}
