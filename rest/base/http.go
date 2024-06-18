package base

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"io"
	"log"
	"net/http"
)

func Call[R any](ctx context.Context, client *http.Client, method, url string, args any) (R, error) {
	var respData R
	req, err := NewRequest(ctx, method, url, args)
	if err != nil {
		return respData, errorcode.Detail(errorcode.BadRequestError, err.Error())
	}
	resp, err := client.Do(req)
	if err != nil {
		return respData, errorcode.Detail(errorcode.DoRequestError, err.Error())
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf(err.Error()+"io.ReadAll", zap.Error(err))
		return respData, errorcode.Detail(errorcode.ReadResponseError, err.Error())
	}
	log.Printf("call %s:%s response %s\n", method, url, string(body))
	//几种错误处理
	if resp.StatusCode != http.StatusOK {
		return respData, errorcode.Detail(errorcode.RequestFailedError, string(body))
	}
	err = jsoniter.Unmarshal(body, &respData)
	if err != nil {
		log.Printf("json.Unmarshal error:%v", err.Error())
		return respData, errorcode.Detail(errorcode.UnmarshalResponseError, err.Error())
	}
	return respData, nil
}
