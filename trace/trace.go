package trace

import (
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/ar_trace"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/exporter/public"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func InitTracer(anyRobotURL, name, version, instance string) *sdktrace.TracerProvider {
	var traceClient public.Client
	if anyRobotURL == "" {
		traceClient = public.NewStdoutClient("./AnyRobotTrace.txt")
	} else {
		traceClient = public.NewHTTPClient(public.WithAnyRobotURL(anyRobotURL))
	}
	traceExporter := ar_trace.NewExporter(traceClient)
	public.SetServiceInfo(name, version, instance)
	tracerProvider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(traceExporter), sdktrace.WithResource(ar_trace.TraceResource()))
	otel.SetTracerProvider(tracerProvider)
	tracerPropagator := propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})
	otel.SetTextMapPropagator(tracerPropagator)
	return tracerProvider
}
