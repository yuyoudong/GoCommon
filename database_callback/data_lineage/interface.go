package data_lineage

import "gorm.io/gorm"

// MessageSender 发送消息的，一般是MQ，抽象成接口，以防各个项目不同的MQ实现
// 各个项目的实现应该将topic隐藏其中
type MessageSender interface {
	Send(body []byte) error
}

type LineageOption interface {
	Create(db *gorm.DB) ([]any, error)
	Update(db *gorm.DB) (any, error)
	Delete(db *gorm.DB) (any, error)
}
