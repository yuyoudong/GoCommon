package gin_middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/jinguoxing/af-go-frame/core/errorx/agcodes"
	"github.com/jinguoxing/af-go-frame/core/errorx/agerrors"
	"github.com/jinguoxing/af-go-frame/core/transport/rest/ginx"
)

func AbortResponse(c *gin.Context, err error) {
	var code = agerrors.Code(err)
	if err == nil {
		code = agcodes.CodeNotAuthorized
	}
	c.AbortWithStatusJSON(c.Writer.Status(), ginx.HttpError{
		Code:        code.GetErrorCode(),
		Description: code.GetDescription(),
		Solution:    code.GetSolution(),
		Cause:       code.GetCause(),
		Detail:      code.GetErrorDetails(),
	})
}
