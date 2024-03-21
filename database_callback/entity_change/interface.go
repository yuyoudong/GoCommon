package entity_change

import "gorm.io/gorm"

type Register interface {
	RegisterCallback(db *gorm.DB)
}

// BusinessEntity 实现了该接口，就会有消息投递到MQ， AD接受到消息后就会重新构建图谱
type BusinessEntity interface {
	//GraphName 返回该实体属于哪些图谱，然后对应的消息发送出去
	//返回值是图谱的名称，表示该实体是那些图谱需要的
	GraphName() []string
}

// MessageSender 发送消息的，一般是MQ，抽象成接口，以防各个项目不同的MQ实现
// 各个项目的实现应该将topic隐藏其中
type MessageSender interface {
	Send(body []byte) error
}
