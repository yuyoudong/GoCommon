package base

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

func StatusCodeNotOK(errorMsg string, statusCode int, body []byte) error {
	if statusCode == http.StatusBadRequest || statusCode == http.StatusInternalServerError || statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden {
		res := new(errorcode.ErrorCodeFullInfo)
		if err := jsoniter.Unmarshal(body, res); err != nil {
			log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
			return err
		}
		log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
		return errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
	} else {
		log.Error(errorMsg+"http status error", zap.Int("status", statusCode))
		return errors.New("http status error: " + strconv.Itoa(statusCode))
	}
}

// DOWithToken 根据 context 设置 HTTP Header Authorization，发送 HTTP 请求
func DOWithToken(ctx context.Context, errorMsg string, method string, urlStr string, client *http.Client, req any) (int, []byte, error) {
	auth, err := interception.AuthFromContextCompatible(ctx)
	if err != nil {
		return 0, nil, err
	}
	var reqBody io.Reader
	switch method {
	case http.MethodGet:
		reqBody = nil
	case http.MethodDelete:
		reqBody = nil
	case http.MethodPost:
		jsonReq, err := jsoniter.Marshal(req)
		if err != nil {
			return 0, nil, err
		}
		reqBody = bytes.NewReader(jsonReq)
	}

	request, _ := http.NewRequest(method, urlStr, reqBody)
	request.Header.Set("Authorization", auth)

	resp, err := client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return 0, nil, err
	}
	return resp.StatusCode, body, nil
}

// DOWithOutToken 发送 HTTP 请求, 内部接口无token
func DOWithOutToken(ctx context.Context, errorMsg string, method string, urlStr string, client *http.Client, req any) (int, []byte, error) {
	var reqBody io.Reader
	switch method {
	case http.MethodGet:
		reqBody = nil
	case http.MethodDelete:
		reqBody = nil
	case http.MethodPost:
		jsonReq, err := jsoniter.Marshal(req)
		if err != nil {
			return 0, nil, err
		}
		reqBody = bytes.NewReader(jsonReq)
	}

	request, _ := http.NewRequest(method, urlStr, reqBody)

	resp, err := client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return 0, nil, err
	}
	return resp.StatusCode, body, nil
}

func CallWithToken(ctx context.Context, client *http.Client, errorMsg string, method string, urlStr string, postReq any, res any, code string) error {
	auth, err := interception.AuthFromContextCompatible(ctx)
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
	}

	request, _ := http.NewRequest(method, urlStr, reqBody)
	request.Header.Set("Authorization", auth)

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

func CallWithTokenNoCode(ctx context.Context, client *http.Client, errorMsg string, method string, urlStr string, postReq any, res any) (err error) {
	auth, err := interception.AuthFromContextCompatible(ctx)
	if err != nil {
		return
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
			return err
		}
		reqBody = bytes.NewReader(jsonReq)
	}

	request, _ := http.NewRequest(method, urlStr, reqBody)
	request.Header.Set("Authorization", auth)

	resp, err := client.Do(request.WithContext(ctx))
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"client.Do error", zap.Error(err))
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"io.ReadAll", zap.Error(err))
		return
	}
	log.Infof(errorMsg+" body:%s \n ", body)
	if resp.StatusCode != http.StatusOK {
		return StatusCodeNotOK(errorMsg, resp.StatusCode, body)
	}

	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.WithContext(ctx).Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return
	}
	return nil
}
