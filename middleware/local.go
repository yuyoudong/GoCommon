package middleware

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

func LocalToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenID := c.GetHeader("Authorization")
		userInfo := &User{
			ID:   "266c6a42-6131-4d62-8f39-853e7093701c",
			Name: "admin",
		}
		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, tokenID)
		c.Set(interception.TokenType, interception.TokenTypeUser)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.InfoName, userInfo))
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.Token, tokenID))

		c.Next()
	}
}

func LocalAppToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenID := c.GetHeader("Authorization")
		token := strings.TrimPrefix(tokenID, "Bearer ")
		tokenType, _ := strconv.Atoi(c.GetHeader("token_type"))
		userInfo := &User{
			ID:       c.GetHeader("id"),
			Name:     c.GetHeader("name"),
			UserType: tokenType,
		}

		c.Set(interception.InfoName, userInfo)
		c.Set(interception.Token, token)
		c.Set(interception.TokenType, tokenType)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.InfoName, userInfo))
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.Token, token))
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), interception.TokenType, tokenType))

		c.Next()
	}
}
