package audit

import (
	audit "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
)

// Logger is an interface to an abstract logging implementation. This is a
// concrete type for performance reasons, but all the real work is passed on to
// a LogSink. Implementations of LogSink should provide their own constructors
// that return Logger, not LogSink.
//
// Normally the sink should be used only indirectly.
type Logger struct {
	sink LogSink
}

// New returns a new Logger instance. This is primarily used by libraries
// implementing LogSink, rather than end users. Passing a nil sink will create a
// Logger which discards all log records.
func New(sink LogSink) Logger { return Logger{sink: sink} }

// IsZero returns true if this logger is an uninitialized zero value
func (l Logger) IsZero() bool {
	return l.sink == nil
}

// Info logs at INFO level.
func (l Logger) Info(operation audit.Operation, obj audit.ResourceObject) {
	if l.sink == nil {
		return
	}
	l.sink.Info(audit.LevelInfo, operation, obj)
}

// Warn logs at WARN level.
func (l Logger) Warn(operation audit.Operation, obj audit.ResourceObject) {
	if l.sink == nil {
		return
	}
	l.sink.Info(audit.LevelWarn, operation, obj)
}

// WithOperator returns a new Logger instance with the specified Operator.
func (l Logger) WithOperator(operator *audit.Operator) Logger {
	if l.sink == nil {
		return l
	}
	l.sink = l.sink.WithOperator(operator)
	return l
}

// LogSink represents a logging implementation. End-users will generally not
// interact with this type.
type LogSink interface {
	// Info logs a audit record at specific level.
	Info(level audit.Level, operation audit.Operation, object audit.ResourceObject)

	// WithOperator returns a new LogSink with the specified Operator.
	WithOperator(operator *audit.Operator) LogSink
}
