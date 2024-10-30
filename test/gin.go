package test

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
)

const missingValue = "(MISSING)"

func NewGinContextWithKeysAndValues(t *testing.T, keysAndValues ...any) *gin.Context {
	c := &gin.Context{}
	for i := 0; i < len(keysAndValues); i += 2 {
		k := keysAndValues[i]
		sk, ok := k.(string)
		if !ok {
			sk = fmt.Sprintf("%s", k)
		}

		var v any
		if i+1 < len(keysAndValues) {
			v = keysAndValues[i+1]
		} else {
			v = missingValue
		}

		c.Set(sk, v)
	}
	return c
}
