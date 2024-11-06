package mq

import (
	"errors"
	"net/http"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/workflow/common"
	mq_common "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/workflow/mq/common"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/workflow/mq/kafka"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/workflow/mq/nsq"
)

func NewMQ(httpClient *http.Client, conf *common.MQConf) (mq_common.MQInterface, error) {
	switch conf.MqType {
	case common.MQ_TYPE_NSQ:
		return nsq.NewNSQ(httpClient, conf)
	case common.MQ_TYPE_KAFKA:
		return kafka.NewKafka(conf)
	default:
		return nil, errors.New("unknown mq type")
	}
}
