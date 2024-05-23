package rest

import (
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/logx/zapx"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	af_trace "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"go.opentelemetry.io/otel/sdk/trace"
)

//暂时初始化该包的日志，是为了rest里面的日志能自由使用,  后续应该使用注入的方式

func InitTraceAndLog(tc common.TelemetryConf, enableTrace string) (tracerProvider *trace.TracerProvider) {
	log.InitLogger(zapx.LogConfigs{}, &tc)
	if enableTrace == "true" {
		tc.TraceEnabled = true
		// 初始化ar_trace
		tracerProvider = af_trace.InitTracer(&tc, "")
	}
	return tracerProvider
}
