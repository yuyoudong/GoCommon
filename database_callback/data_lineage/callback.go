package data_lineage

import (
	"context"
	"gorm.io/gorm"
)

// SendLineageCreateMsg 发送实体新建消息
func (c *LineageSender) SendLineageCreateMsg(db *gorm.DB) {
	if db.Statement != nil {
		go c.Send(context.Background(), db.Statement.Model, ChangeOptionCreate)
	}
}

// SendLineageUpdateMsg 发送实体更新消息
func (c *LineageSender) SendLineageUpdateMsg(db *gorm.DB) {
	if db.Statement != nil {
		go c.Send(context.Background(), db.Statement.Model, ChangeOptionUpdate)
	}
}

// SendLineageDeleteMsg 发送实体删除消息
func (c *LineageSender) SendLineageDeleteMsg(db *gorm.DB) {
	if db.Statement != nil {
		go c.Send(context.Background(), db.Statement.Model, ChangeOptionDelete)
	}
}

// RegisterCallback 注册回调
func (c *LineageSender) RegisterCallback(client *gorm.DB) {
	client.Callback().Create().Register("create_lineage_msg:after_save", c.SendLineageCreateMsg)
	client.Callback().Update().Register("update_lineage_msg:after_update", c.SendLineageUpdateMsg)
	client.Callback().Delete().Register("delete_lineage_msg:after_delete", c.SendLineageDeleteMsg)
}
