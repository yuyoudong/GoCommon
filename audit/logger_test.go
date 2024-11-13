package audit

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	audit "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
)

type fakeLogger struct {
	operator *audit.Operator

	logged bool

	loggedLevel     audit.Level
	loggedOperation audit.Operation
	loggedObject    audit.ResourceObject
}

// Info implements LogSink.
func (f *fakeLogger) Info(level audit.Level, operation audit.Operation, object audit.ResourceObject) {
	f.logged = true
	f.loggedLevel = level
	f.loggedOperation = operation
	f.loggedObject = object
}

// WithOperator implements LogSink.
func (f *fakeLogger) WithOperator(operator *audit.Operator) LogSink {
	f.operator = operator
	return f
}

var _ LogSink = &fakeLogger{}

type fakeResourceObject struct {
	Name string `json:"name,omitempty"`

	Detail json.RawMessage
}

// GetName implements v1.ResourceObject.
func (o *fakeResourceObject) GetName() string {
	return o.Name
}

// GetDetail implements v1.ResourceObject.
func (o *fakeResourceObject) GetDetail() json.RawMessage {
	return o.Detail
}

var _ audit.ResourceObject = &fakeResourceObject{}

func TestNew(t *testing.T) {
	sink := &fakeLogger{}
	logger := New(sink)
	assert.Equal(t, sink, logger.sink)
}

func TestLogger_IsZero(t *testing.T) {
	var logger Logger
	// logger without sink
	assert.True(t, logger.IsZero())
	// logger with sink
	logger.sink = &fakeLogger{}
	assert.False(t, logger.IsZero())
}

func TestLogger_Info(t *testing.T) {
	var (
		operation = audit.Operation("example-operation")
		object    = &fakeResourceObject{Name: "example-object", Detail: json.RawMessage(`{"hello":"world"}`)}
		sink      = &fakeLogger{}
	)

	var logger Logger

	// logger without sink, won't panic
	assert.NotPanics(t, func() { logger.Info(operation, object) })

	// log at info level
	logger = New(sink)
	logger.Info(operation, object)
	assert.True(t, sink.logged)
	assert.Equal(t, audit.LevelInfo, sink.loggedLevel)
	assert.Equal(t, operation, sink.loggedOperation)
	assert.Equal(t, object, sink.loggedObject)
}

func TestLogger_Warn(t *testing.T) {
	var (
		operation = audit.Operation("example-operation")
		object    = &fakeResourceObject{Name: "example-object", Detail: json.RawMessage(`{"hello":"world"}`)}
		sink      = &fakeLogger{}
	)

	var logger Logger

	// logger without sink, won't panic
	assert.NotPanics(t, func() { logger.Warn(operation, object) })

	// log at warn level
	logger = New(sink)
	logger.Warn(operation, object)
	assert.True(t, sink.logged)
	assert.Equal(t, audit.LevelWarn, sink.loggedLevel)
	assert.Equal(t, operation, sink.loggedOperation)
	assert.Equal(t, object, sink.loggedObject)
}

func TestLogger_WithOperator(t *testing.T) {
	var (
		oldOperator = &audit.Operator{Name: "Old Operator"}
		newOperator = &audit.Operator{Name: "New Operator"}
	)

	// logger without sink, won't panic
	assert.NotPanics(t, func() { New(nil).WithOperator(oldOperator) })

	sink := &fakeLogger{operator: oldOperator}
	logger := New(sink)
	logger = logger.WithOperator(newOperator)
	assert.Equal(t, &fakeLogger{operator: newOperator}, logger.sink)
}
