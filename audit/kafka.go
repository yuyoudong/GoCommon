package audit

import (
	"encoding/json"
	"fmt"

	"github.com/IBM/sarama"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
)

// 向 Kafka 记录日志
type kafka struct {
	client sarama.SyncProducer
}

func NewKafka(client sarama.SyncProducer) Logger {
	return Logger{
		sink: &kafka{
			client: client,
		},
	}
}

// LogEvent implements LogSink.
func (k *kafka) LogEvent(event *v1.Event) {
	value, err := json.Marshal(event)
	if err != nil {
		value = []byte(fmt.Sprintf("%#v", event))
	}

	m := &sarama.ProducerMessage{
		Topic: v1.KafkaTopic,
		Value: sarama.ByteEncoder(value),
	}

	// TODO: Retry
	if _, _, err := k.client.SendMessage(m); err != nil {
		panic(fmt.Sprintf("send message %s to kafka fail: %v", value, err))
	}
}

var _ LogSink = &kafka{}
