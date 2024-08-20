package interception

import (
	"context"

	"github.com/gin-gonic/gin"
)

// contextKeyBearerToken 是从 context.Context 获取 BearerToken 的 key。
//
// 对于 HTTP Header "Authorization: Bearer ory_at_xxxx"，BearerToken 是其中的
// "ory_at_xxxx"
const contextKeyBearerToken = "GoCommon/interception.BearerToken"

// NewContextWithBearerToken 生成一个包含 BearerToken 的 context.Context
func NewContextWithBearerToken(parent context.Context, t string) context.Context {
	return context.WithValue(parent, contextKeyBearerToken, t)
}

// SetGinContextWithBearerToken 把 BearerToken 保存在 gin.Context
func SetGinContextWithBearerToken(c *gin.Context, t string) {
	c.Set(contextKeyBearerToken, t)
}

// BearerTokenFromContext 从 context.Context 获取 BearerToken，如果未找到或类型不符返回 error
func BearerTokenFromContext(ctx context.Context) (string, error) {
	v := ctx.Value(contextKeyBearerToken)
	if v == nil {
		return "", ErrNotExist
	}

	t, ok := v.(string)
	if !ok {
		return "", ErrUnexpectedType
	}

	return t, nil
}
