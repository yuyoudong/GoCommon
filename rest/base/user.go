package base

import (
	"context"
	"runtime"
	"strconv"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

func ObtainToken(c context.Context) string {
	value := c.Value(interception.Token)
	if value == nil {
		return ""
	}
	token, ok := value.(string)
	if !ok {
		return ""
	}
	return token
}

func GetToken(ctx context.Context) (string, error) {
	value := ctx.Value(interception.Token)
	if value == nil {
		log.WithContext(ctx).Error("GetToken Get interception.Token  not exist")
		return "", errorcode.Desc(errorcode.ContextNotHaveToken)
	}
	token, ok := value.(string)
	if !ok {
		pc, _, line, _ := runtime.Caller(1)
		log.WithContext(ctx).Error("GetToken transfer string  error" + runtime.FuncForPC(pc).Name() + " | " + strconv.Itoa(line))
		return "", errorcode.Desc(errorcode.ContextNotHaveToken)
	}
	if len(token) == 0 {
		log.WithContext(ctx).Error("Get token len 0")
		return "", errorcode.Desc(errorcode.ContextNotHaveToken)
	}
	return token, nil
}
