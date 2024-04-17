package base

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"fmt"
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
		return respData, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return respData, err
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf(err.Error()+"io.ReadAll", zap.Error(err))
		return respData, errorcode.Detail(errorcode.GetRolesInfo, err.Error())
	}
	log.Printf(string(body))
	//几种错误处理
	if resp.StatusCode != http.StatusOK {
		return respData, fmt.Errorf("invalid request")
	}
	err = jsoniter.Unmarshal(body, &respData)
	if err != nil {
		log.Printf(err.Error()+" json.Unmarshal error", zap.Error(err))
		return respData, errorcode.Detail(errorcode.GetRolesInfo, err)
	}
	return respData, nil
}
