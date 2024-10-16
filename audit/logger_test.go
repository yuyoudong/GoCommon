package audit

import (
	"testing"

	"github.com/stretchr/testify/assert"

	audit "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
)

type fakeLogger struct {
	operator *audit.Operator

	logged bool

	loggedInfoOperation audit.Operation
	loggedInfoSource    audit.ResourceObject
	loggedInfoTarget    audit.ResourceObject

	loggedWarnOperation audit.Operation
	loggedWarnSource    audit.ResourceObject
	loggedWarnTarget    audit.ResourceObject
}

// Info implements LogSink.
func (f *fakeLogger) Info(operation audit.Operation, source audit.ResourceObject, target audit.ResourceObject) {
	f.logged = true
	f.loggedInfoOperation = operation
	f.loggedInfoSource = source
	f.loggedInfoTarget = target
}

// Warn implements LogSink.
func (f *fakeLogger) Warn(operation audit.Operation, source audit.ResourceObject, target audit.ResourceObject) {
	f.logged = true
	f.loggedWarnOperation = operation
	f.loggedWarnSource = source
	f.loggedWarnTarget = target
}

// WithOperator implements LogSink.
func (f *fakeLogger) WithOperator(operator *audit.Operator) LogSink {
	f.operator = operator
	return f
}

var _ LogSink = &fakeLogger{}

type fakeResourceObject struct {
	Name string `json:"name,omitempty"`
}

// GetName implements v1.ResourceObject.
func (o *fakeResourceObject) GetName() string {
	return o.Name
}

var _ audit.ResourceObject = &fakeResourceObject{}

func TestNew(t *testing.T) {
	sink := &fakeLogger{}
	logger := New(sink)
	assert.Equal(t, sink, logger.sink)
}

func TestLogger_Info(t *testing.T) {
	var (
		operation = audit.Operation("example-operation")
		source    = &fakeResourceObject{Name: "example-source-resource"}
		target    = &fakeResourceObject{Name: "example-target-resource"}
		sink      = &fakeLogger{}
	)

	var logger Logger

	// logger without sink, won't panic
	assert.NotPanics(t, func() { logger.Info(operation, source, target) })

	// log at info level
	logger = New(sink)
	logger.Info(operation, source, target)
	assert.True(t, sink.logged)
	assert.Equal(t, operation, sink.loggedInfoOperation)
	assert.Equal(t, source, sink.loggedInfoSource)
	assert.Equal(t, target, sink.loggedInfoTarget)
	assert.Empty(t, sink.loggedWarnOperation)
	assert.Nil(t, sink.loggedWarnSource)
	assert.Nil(t, sink.loggedWarnTarget)
}

func TestLogger_Warn(t *testing.T) {
	var (
		operation = audit.Operation("example-operation")
		source    = &fakeResourceObject{Name: "example-source-resource"}
		target    = &fakeResourceObject{Name: "example-target-resource"}
		sink      = &fakeLogger{}
	)

	var logger Logger

	// logger without sink, won't panic
	assert.NotPanics(t, func() { logger.Warn(operation, source, target) })

	// log at warn level
	logger = New(sink)
	logger.Warn(operation, source, target)
	assert.True(t, sink.logged)
	assert.Equal(t, operation, sink.loggedWarnOperation)
	assert.Equal(t, source, sink.loggedWarnSource)
	assert.Equal(t, target, sink.loggedWarnTarget)
	assert.Empty(t, sink.loggedInfoOperation)
	assert.Nil(t, sink.loggedInfoSource)
	assert.Nil(t, sink.loggedInfoTarget)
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
