package interception

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestNewContextWithBearerToken(t *testing.T) {
	ctx := NewContextWithBearerToken(context.Background(), "TEST_BEARER_TOKEN")

	v := ctx.Value(contextKeyBearerToken)
	assert.Equal(t, "TEST_BEARER_TOKEN", v)
}

func TestSetGinContextWithBearerToken(t *testing.T) {
	c := new(gin.Context)

	SetGinContextWithBearerToken(c, "TEST_BEARER_TOKEN")

	v, exists := c.Get(contextKeyBearerToken)
	assert.Equal(t, "TEST_BEARER_TOKEN", v)
	assert.True(t, exists)

	auth, err := BearerTokenFromContext(c)
	assert.Equal(t, "TEST_BEARER_TOKEN", auth)
	assert.NoError(t, err)
}

func TestBearerTokenFromContext(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr error
	}{
		{
			name: "Success",
			args: args{
				ctx: NewContextWithBearerToken(context.Background(), "TEST_BEARER_TOKEN"),
			},
			want: "TEST_BEARER_TOKEN",
		},
		{
			name: "NotExist",
			args: args{
				ctx: context.Background(),
			},
			wantErr: ErrNotExist,
		},
		{
			name: "UnexpectedType",
			args: args{
				ctx: context.WithValue(context.Background(), contextKeyBearerToken, 12450),
			},
			wantErr: ErrUnexpectedType,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BearerTokenFromContext(tt.args.ctx)
			assert.Equal(t, tt.want, got)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
