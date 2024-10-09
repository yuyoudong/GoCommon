package audit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	audit "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/common"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/field"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/log"
	"devops.aishu.cn/AISHUDevOps/ONE-Architecture/_git/TelemetrySDK-Go.git/span/runtime"
)

type fakeSampleLogger struct {
	callInfoField *callFieldArgs
	callWarnField *callFieldArgs
}

type callFieldArgs struct {
	message field.Field
	typ     string
	options []field.LogOptionFunc
}

// Close implements log.Logger.
func (f *fakeSampleLogger) Close() {
	panic("unimplemented")
}

// Debug implements log.Logger.
func (f *fakeSampleLogger) Debug(message string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// DebugField implements log.Logger.
func (f *fakeSampleLogger) DebugField(message field.Field, typ string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// Error implements log.Logger.
func (f *fakeSampleLogger) Error(message string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// ErrorField implements log.Logger.
func (f *fakeSampleLogger) ErrorField(message field.Field, typ string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// Fatal implements log.Logger.
func (f *fakeSampleLogger) Fatal(message string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// FatalField implements log.Logger.
func (f *fakeSampleLogger) FatalField(message field.Field, typ string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// Info implements log.Logger.
func (f *fakeSampleLogger) Info(message string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// InfoField implements log.Logger.
func (f *fakeSampleLogger) InfoField(message field.Field, typ string, options ...field.LogOptionFunc) {
	f.callInfoField = &callFieldArgs{message: message, typ: typ, options: options}
}

// SetLevel implements log.Logger.
func (f *fakeSampleLogger) SetLevel(level int) {
	panic("unimplemented")
}

// SetRuntime implements log.Logger.
func (f *fakeSampleLogger) SetRuntime(*runtime.Runtime) {
	panic("unimplemented")
}

// SetSample implements log.Logger.
func (f *fakeSampleLogger) SetSample(sample float32) {
	panic("unimplemented")
}

// Trace implements log.Logger.
func (f *fakeSampleLogger) Trace(message string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// TraceField implements log.Logger.
func (f *fakeSampleLogger) TraceField(message field.Field, typ string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// Warn implements log.Logger.
func (f *fakeSampleLogger) Warn(message string, options ...field.LogOptionFunc) {
	panic("unimplemented")
}

// WarnField implements log.Logger.
func (f *fakeSampleLogger) WarnField(message field.Field, typ string, options ...field.LogOptionFunc) {
	f.callWarnField = &callFieldArgs{message: message, typ: typ, options: options}
}

var _ log.Logger = &fakeSampleLogger{}

func TestNewTelemetryLoggerOrDiscard(t *testing.T) {
	tests := []struct {
		name      string
		config    *common.TelemetryConf
		assertion assert.ValueAssertionFunc
	}{
		{
			name:      "success",
			config:    &common.TelemetryConf{AuditEnabled: true},
			assertion: assert.NotNil,
		},
		{
			name:      "discard",
			config:    &common.TelemetryConf{},
			assertion: assert.Nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := NewTelemetryLoggerOrDiscard(tt.config)
			tt.assertion(t, logger.sink)
		})
	}
}

func Test_telemetryLogger_Info(t *testing.T) {
	var (
		sampleLogger = &fakeSampleLogger{}
		operation    = audit.Operation("Example Operation")
		source       = &fakeResourceObject{Name: "Example Resource"}
		target       = &fakeResourceObject{Name: "ExampleResource"}
	)

	logger := telemetryLogger{logger: sampleLogger}

	logger.Info(operation, source, target)

	want := &callFieldArgs{
		message: &field.JsonFiled{Data: logger.generateRecord(operation, source, target)},
		typ:     audit.BodyTypeResourceOperation,
	}

	assert.Equal(t, want, sampleLogger.callInfoField)
}

func Test_telemetryLogger_Warn(t *testing.T) {
	var (
		sampleLogger = &fakeSampleLogger{}
		operation    = audit.Operation("Example Operation")
		source       = &fakeResourceObject{Name: "Example Resource"}
		target       = &fakeResourceObject{Name: "ExampleResource"}
	)

	logger := telemetryLogger{logger: sampleLogger}

	logger.Warn(operation, source, target)

	want := &callFieldArgs{
		message: &field.JsonFiled{Data: logger.generateRecord(operation, source, target)},
		typ:     audit.BodyTypeResourceOperation,
	}

	assert.Equal(t, want, sampleLogger.callWarnField)
}

func Test_telemetryLogger_WithOperator(t *testing.T) {
	var (
		oldOperator = &audit.Operator{Name: "Old Operator"}
		newOperator = &audit.Operator{Name: "New Operator"}

		underlyingLogger = &fakeSampleLogger{}
	)

	var oldLogger LogSink = &telemetryLogger{operator: oldOperator, logger: underlyingLogger}
	var newLogger = oldLogger.WithOperator(newOperator)

	if sink, ok := oldLogger.(*telemetryLogger); !assert.True(t, ok) {
		return
	} else {
		assert.Same(t, oldOperator, sink.operator)
		assert.Same(t, underlyingLogger, sink.logger)
	}

	if sink, ok := newLogger.(*telemetryLogger); !assert.True(t, ok) {
		return
	} else {
		assert.Same(t, newOperator, sink.operator)
		assert.Same(t, underlyingLogger, sink.logger)
	}
}

func Test_telemetryLogger_generateSimplifiedChineseDescription(t *testing.T) {
	type args struct {
		operation audit.Operation
		source    audit.ResourceObject
		target    audit.ResourceObject
	}
	tests := []struct {
		name     string
		operator *audit.Operator
		args     args
		want     string
	}{
		{
			name:     "参数完整",
			operator: &audit.Operator{Name: "Remilia"},
			args:     args{operation: audit.OperationGenerateAPI, target: &fakeResourceObject{Name: "这是一个测试接口"}},
			want:     `用户"Remilia"生成接口"这是一个测试接口"`,
		},
		{
			name: "未定义用户",
			args: args{operation: audit.OperationGenerateAPI, target: &fakeResourceObject{Name: "这是一个测试接口"}},
			want: `用户"未命名用户"生成接口"这是一个测试接口"`,
		},
		{
			name:     "未定义操作名称",
			operator: &audit.Operator{Name: "Remilia"},
			args:     args{operation: audit.Operation("hello_api"), target: &fakeResourceObject{Name: "这是一个测试接口"}},
			want:     `用户"Remilia"未知操作"这是一个测试接口"`,
		},
		{
			name:     "未定义资源",
			operator: &audit.Operator{Name: "Remilia"},
			args:     args{operation: audit.OperationGenerateAPI},
			want:     `用户"Remilia"生成接口"未命名资源"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := &telemetryLogger{operator: tt.operator}
			assert.Equal(t, tt.want, l.generateSimplifiedChineseDescription(tt.args.operation, tt.args.source, tt.args.target))
		})
	}
}

type resourceAPIForTesting struct {
	ID             string `json:"id,omitempty"`
	Name           string `json:"name,omitempty"`
	OwnerName      string `json:"owner_name,omitempty"`
	SubjectPath    string `json:"subject_path,omitempty"`
	DepartmentPath string `json:"department_path,omitempty"`
}

// GetName implements v1.ResourceObject.
func (r *resourceAPIForTesting) GetName() string {
	return r.Name
}

var _ audit.ResourceObject = &resourceAPIForTesting{}

func TestReal(t *testing.T) {
	config := &common.TelemetryConf{AuditUrl: "http://10.4.119.160/api/feed_ingester/v1/jobs/job-12d627fb523d7362/events", AuditEnabled: true}
	operator := &audit.Operator{
		Type: audit.OperatorAuthenticatedUser,
		ID:   "01917e7a-8019-7364-bb24-5b39d9f57e45",
		Name: "Remilia Scarlet",
		Department: []audit.Department{
			{
				ID:   "01907b6d-9511-7dd5-8599-566a82034379/01907b6d-9511-7ddf-ad3f-c4b6a84fc0fc",
				Name: "東方幻想鄉/紅魔館",
			},
		},
		Agent: &audit.Agent{
			Type: audit.AgentWeb,
			IP:   "1.2.3.4",
			IPs: []string{
				"1.2.3.4",
				"1.2.3.5",
				"1.2.3.6",
				"1.2.3.7",
			},
		},
	}
	logger := NewTelemetryLoggerOrDiscard(config).WithOperator(operator)
	logger.Info(audit.OperationRegisterAPI, nil, &resourceAPIForTesting{
		ID:             "01917e76-2c13-742e-803b-a87f579c7771",
		Name:           "test-0823-1725",
		OwnerName:      "Flandre Scarlet",
		SubjectPath:    "二次元/東方幻想鄉",
		DepartmentPath: "東方幻想鄉/紅魔館",
	})

	// wait for sending log to anyrobot
	time.Sleep(time.Second)
}
