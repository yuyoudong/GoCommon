package middleware

import (
	"github.com/gin-gonic/gin"
	"strings"
)

const API_MENU_KEY = "api_menu_keys"

func Set(menus ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(API_MENU_KEY, strings.Join(menus, ","))
		c.Next()
	}
}
