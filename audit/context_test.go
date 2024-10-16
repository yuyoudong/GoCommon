package audit

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewContext(t *testing.T) {
	want := New(&fakeLogger{})

	ctx := NewContext(context.Background(), want)

	v := ctx.Value(contextKey{})

	if !assert.NotNil(t, v) {
		return
	}

	got, ok := v.(Logger)
	if !assert.True(t, ok) {
		return
	}

	assert.Equal(t, want, got)
}

func Test_fromStdContext(t *testing.T) {
	logger := New(&fakeLogger{})

	tests := []struct {
		name    string
		ctx     context.Context
		want    Logger
		wantErr error
	}{
		{
			name: "成功",
			ctx:  context.WithValue(context.Background(), contextKey{}, logger),
			want: logger,
		},
		{
			name:    "未找到",
			ctx:     context.Background(),
			wantErr: ErrNotFound,
		},
		{
			name:    "类型错误",
			ctx:     context.WithValue(context.Background(), contextKey{}, "logger"),
			wantErr: ErrUnexpectedType,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fromStdContext(tt.ctx)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, got, tt.want)
		})
	}
}

type fakeCustomContext struct {
	context.Context

	Data map[string]any
}

// Get implements CustomContext.
func (f *fakeCustomContext) Get(key string) (value any, exists bool) {
	value, exists = f.Data[key]
	return
}

// Set implements CustomContext.
func (f *fakeCustomContext) Set(key string, value any) {
	f.Data[key] = value
}

var (
	_ CustomContext   = &fakeCustomContext{}
	_ context.Context = &fakeCustomContext{}
)

func TestSetCustomContext(t *testing.T) {
	logger := New(&fakeLogger{})

	cc := &fakeCustomContext{Data: make(map[string]any)}

	SetCustomContext(cc, logger)

	assert.Equal(t, logger, cc.Data[contextKey{}.String()])
}

func Test_fromCustomContext(t *testing.T) {
	logger := New(&fakeLogger{})

	tests := []struct {
		name    string
		ctx     CustomContext
		want    Logger
		wantErr error
	}{
		{
			name: "成功",
			ctx:  &fakeCustomContext{Data: map[string]any{contextKey{}.String(): logger}},
			want: logger,
		},
		{
			name:    "未找到",
			ctx:     &fakeCustomContext{Data: make(map[string]any)},
			wantErr: ErrNotFound,
		},
		{
			name:    "类型错误",
			ctx:     &fakeCustomContext{Data: map[string]any{contextKey{}.String(): "logger"}},
			wantErr: ErrUnexpectedType,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fromCustomContext(tt.ctx)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, got, tt.want)
		})
	}
}

func TestFromContext(t *testing.T) {
	logger := New(&fakeLogger{})

	tests := []struct {
		name    string
		ctx     context.Context
		want    Logger
		wantErr error
	}{
		{
			name: "from std context",
			ctx:  context.WithValue(context.Background(), contextKey{}, logger),
			want: logger,
		},
		{
			name:    "from std context unexpected type",
			ctx:     context.WithValue(context.Background(), contextKey{}, "logger"),
			wantErr: ErrUnexpectedType,
		},
		{
			name: "from custom context",
			ctx:  &fakeCustomContext{Data: map[string]any{contextKey{}.String(): logger}, Context: context.Background()},
			want: logger,
		},
		{
			name:    "from custom context unexpected type",
			ctx:     &fakeCustomContext{Data: map[string]any{contextKey{}.String(): "logger"}, Context: context.Background()},
			wantErr: ErrUnexpectedType,
		},
		{
			name:    "not found",
			ctx:     context.Background(),
			wantErr: ErrNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FromContext(tt.ctx)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, got, tt.want)
		})
	}
}

func TestFromContextOrDiscard(t *testing.T) {
	logger := New(&fakeLogger{})

	tests := []struct {
		name string
		ctx  context.Context
		want Logger
	}{
		{
			name: "成功",
			ctx:  NewContext(context.Background(), logger),
			want: logger,
		},
		{
			name: "未找到",
			ctx:  context.Background(),
			want: Discard(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FromContextOrDiscard(tt.ctx)
			assert.Equal(t, tt.want, got)
		})
	}
}
