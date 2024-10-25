package audit

import (
	"encoding/json"
	"fmt"
	"time"

	audit "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/ar_log"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/public"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/resource"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/encoder"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/field"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/log"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/open_standard"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/runtime"
)

type telemetryLogger struct {
	operator *audit.Operator
	// underlying logger
	logger log.Logger
}

// NewTelemetryLoggerOrDiscard returns a telemetry logger. If auditing is
// disabled, this returns a Logger that discards all audit records.
func NewTelemetryLoggerOrDiscard(config *common.TelemetryConf) Logger {
	if !config.AuditEnabled {
		return Discard()
	}

	public.SetServiceInfo(config.ServerName, config.ServerVersion, "")

	client := public.NewHTTPClient(
		public.WithAnyRobotURL(config.AuditUrl),
		public.WithCompression(1), public.WithTimeout(time.Second),
		public.WithRetry(true, 5*time.Second, 30*time.Second, time.Minute),
	)

	exporter := ar_log.NewExporter(client)

	writer := open_standard.OpenTelemetryWriter(encoder.NewJsonEncoderWithExporters(exporter), resource.LogResource())

	r := runtime.NewRuntime(writer, field.NewSpanFromPool)
	r.SetUploadInternalAndMaxLog(time.Second, 1)
	go r.Run()

	logger := log.NewSamplerLogger(
		log.WithLevel(log.InfoLevel),
		log.WithSample(1.0),
	)
	logger.SetRuntime(r)

	return New(&telemetryLogger{logger: logger})
}

// Info implements LogSink.
func (l *telemetryLogger) Info(operation audit.Operation, source, target audit.ResourceObject) {
	l.logger.InfoField(&field.JsonFiled{Data: l.generateRecord(operation, source, target)}, audit.BodyTypeResourceOperation)
}

// Warn implements LogSink.
func (l *telemetryLogger) Warn(operation audit.Operation, source, target audit.ResourceObject) {
	l.logger.WarnField(&field.JsonFiled{Data: l.generateRecord(operation, source, target)}, audit.BodyTypeResourceOperation)
}

// WithOperator implements LogSink.
func (l *telemetryLogger) WithOperator(operator *audit.Operator) LogSink {
	clone := *l
	clone.operator = operator
	return &clone
}

// generateRecord returns a audit record based on operation, source object and
// target object.
func (l *telemetryLogger) generateRecord(operation audit.Operation, source, target audit.ResourceObject) *audit.Record {
	var sourceJSON, targetJSON []byte
	if source != nil {
		sourceJSON, _ = json.Marshal(source)
	}
	if target != nil {
		targetJSON, _ = json.Marshal(target)
	}
	return &audit.Record{
		Description:  l.generateSimplifiedChineseDescription(operation, source, target),
		Operator:     l.operator,
		Operation:    operation,
		SourceObject: sourceJSON,
		TargetObject: targetJSON,
	}
}

// generateSimplifiedChineseDescription generates Simplified Chinese
func (l *telemetryLogger) generateSimplifiedChineseDescription(operation audit.Operation, source, target audit.ResourceObject) string {
	var agentName string = "未命名用户"
	if l.operator != nil {
		agentName = l.operator.Name
	}

	var operationName string = operation.SimplifiedChineseName()

	// 优先使用更新后的名字，也就是 target 的名字
	var objectName string
	switch {
	case target != nil:
		objectName = target.GetName()
	case source != nil:
		objectName = source.GetName()
	default:
		objectName = "未命名资源"
	}

	return fmt.Sprintf("用户%q%s%q", agentName, operationName, objectName)
}

var _ LogSink = &telemetryLogger{}
