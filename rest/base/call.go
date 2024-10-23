package base

import (
	"bytes"
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"io"
	"net/http"
)

func CallWithToken(ctx context.Context, client *http.Client, errorMsg string, method string, urlStr string, postReq any, res any) (err error) {
	auth, err := interception.AuthFromContextCompatible(ctx)
	if err != nil {
		return
	}
	return callWithToken(ctx, client, errorMsg, method, urlStr, postReq, res, auth)
}
func CallWithTokenInternal(ctx context.Context, client *http.Client, errorMsg string, method string, urlStr string, postReq any, res any) (err error) {
	return callWithToken(ctx, client, errorMsg, method, urlStr, postReq, res, "")
}
func callWithToken(ctx context.Context, client *http.Client, errorMsg string, method string, urlStr string, postReq any, res any, code string) error {
	head := http.Header{}
	auth, err := interception.AuthFromContextCompatible(ctx)
	head.Set("Authorization", auth)
	if err != nil {
		return errorcode.Detail(code, err.Error())
	}
	var reqBody io.Reader
	switch method {
	case http.MethodGet:
		reqBody = nil
	case http.MethodDelete:
		reqBody = nil
	case http.MethodPost:
		jsonReq, err := jsoniter.Marshal(postReq)
		if err != nil {
			log.WithContext(ctx).Error(errorMsg+" json.Marshal error", zap.Error(err))
			return errorcode.Detail(code, err.Error())
		}
		reqBody = bytes.NewReader(jsonReq)
		head.Set("Content-Type", "application/json")
	}

	request, _ := http.NewRequest(method, urlStr, reqBody)
	request.Header = head
	resp, err := client.Do(request.WithContext(ctx))
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"client.Do error", zap.Error(err))
		return errorcode.Detail(code, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"io.ReadAll", zap.Error(err))
		return errorcode.Detail(code, err.Error())
	}
	log.Infof(errorMsg+" body:%s \n ", body)
	if resp.StatusCode != http.StatusOK {
		return errorcode.Detail(code, StatusCodeNotOK(errorMsg, resp.StatusCode, body).Error())
	}

	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.WithContext(ctx).Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return errorcode.Detail(code, err.Error())
	}
	return nil
}
