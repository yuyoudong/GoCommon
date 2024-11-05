package audit

import (
	"errors"
	"net"
	"strconv"

	audit_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/v2/cipters"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/v2/config"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/v2/public"
	msqclient "devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/proton-mq-go"
)

func newProtonMQExporterConfig(info *msqclient.ProtonMQInfo) (cfg config.ProtonmqExporterConfig, err error) {
	// sub type
	cfg.SubType = config.ExportersSubTyp(info.MQType)
	// broker list
	cfg.BrokerList = append(cfg.BrokerList, net.JoinHostPort(info.Host, strconv.Itoa(info.Port)))
	// topic
	cfg.Topic = "localhost.test.examples.log-to-kafka"
	// username & password
	if info.Auth != nil {
		if info.Auth.Mechanism != msqclient.Plain {
			// exporter/v2 只支持 PLAIN
			err = errors.New("mechanism must be PLAIN")
			return
		}
		if cfg.UserName, err = cipters.RsaEncryptBase64(info.Auth.Username); err != nil {
			return
		}
		if cfg.PassWord, err = cipters.RsaEncryptBase64(info.Auth.Password); err != nil {
			return
		}
	}

	return
}

// 根据 Proton MQ 访问信息创建日志器，发送日志到默认的消息队列 Topic
func NewTelemetryLoggerForProtonMQInfo(info *msqclient.ProtonMQInfo) (Logger, error) {
	return NewTelemetryLoggerForProtonMQInfoWithTopic(info, audit_v1.MQTopic)
}

// 根据 Proton MQ 访问信息创建日志器，发送日志到指定的消息队列 Topic
func NewTelemetryLoggerForProtonMQInfoWithTopic(info *msqclient.ProtonMQInfo, topic string) (Logger, error) {
	cfg, err := newProtonMQExporterConfig(info)
	if err != nil {
		return Logger{}, err
	}

	client, err := public.NewProtonMqClient(&config.ProtonMqExporterTyp{Enable: true, Config: cfg})
	if err != nil {
		return Logger{}, err
	}

	spanLogger := newSpanLogger(client)

	return New(&telemetryLogger{logger: spanLogger}), nil
}
