package interception

import (
	"context"

	"github.com/gin-gonic/gin"
)

const contextKeyUser = "GoCommon/interception.User"

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// NewContextWithUser 生成一个包含 User 的 context.Context
func NewContextWithUser(parent context.Context, t string) context.Context {
	return context.WithValue(parent, contextKeyUser, t)
}

func SetGinContextWithUser(c *gin.Context, u *User) {
	c.Set(contextKeyUser, u)
}

func UserFromGinContext(c *gin.Context) (*User, error) {
	v, exists := c.Get(contextKeyUser)
	if !exists {
		return nil, ErrNotExist
	}

	u, ok := v.(*User)
	if !ok {
		return nil, ErrUnexpectedType
	}

	return u, nil
}

func UserIDFromGinContext(c *gin.Context) (string, error) {
	v, exists := c.Get(contextKeyUser)
	if !exists {
		return "", ErrNotExist
	}

	u, ok := v.(*User)
	if !ok {
		return "", ErrUnexpectedType
	}

	return u.ID, nil
}
