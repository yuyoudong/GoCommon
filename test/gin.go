package test

import (
	"github.com/gin-gonic/gin"
)

type GinContextSpec struct {
	// key/value pairs for gin.Context
	Keys map[string]any
	// http request of gin.Context
	Request HTTPRequestSpec
}

func NewGinContext(spec *GinContextSpec) *gin.Context {
	c := &gin.Context{}

	for k, v := range spec.Keys {
		c.Set(k, v)
	}

	c.Request = NewHTTPRequest(&spec.Request)

	return c
}
