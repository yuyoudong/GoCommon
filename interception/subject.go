package interception

import (
	"context"

	"github.com/gin-gonic/gin"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
)

// contextKeyAuthServiceSubject 是从 context.Context 获取 auth-service/v1.Subject
// 的 key。
const contextKeyAuthServiceSubject = "GoCommon/interception.AuthServiceSubject"

// SetGinContextWithAuthServiceSubject 把 auth-service.Subject 保存在
// gin.Context
func SetGinContextWithAuthServiceSubject(c *gin.Context, s *v1.Subject) {
	c.Set(contextKeyAuthServiceSubject, s)
}

// AuthServiceSubjectFromContext 从 context.Context 获取 auth-service.Subject，
// 如果未找到或类型不符返回 error
func AuthServiceSubjectFromContext(ctx context.Context) (*v1.Subject, error) {
	v := ctx.Value(contextKeyAuthServiceSubject)
	if v == nil {
		return nil, ErrNotExist
	}

	s, ok := v.(*v1.Subject)
	if !ok {
		return nil, ErrUnexpectedType
	}

	return s, nil
}
