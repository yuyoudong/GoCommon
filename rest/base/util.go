package base

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"io"
	"net/http"
)

func StatusCodeNotOK(errorMsg string, statusCode int, body []byte) error {
	if statusCode == http.StatusBadRequest || statusCode == http.StatusInternalServerError || statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden {
		res := new(errorcode.ErrorCodeFullInfo)
		if err := jsoniter.Unmarshal(body, res); err != nil {
			log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
			return errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
		}
		log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
		return errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
	} else {
		log.Error(errorMsg+"http status error", zap.Int("status", statusCode))
		return errorcode.Desc(errorcode.GetDepartmentPrecision)
	}
}

func GetWithToken(ctx context.Context, errorMsg string, urlStr string, client *http.Client) (int, []byte, error) {
	token, err := util.GetToken(ctx)
	if err != nil {
		return 0, nil, err
	}
	request, _ := http.NewRequest(http.MethodGet, urlStr, nil)
	request.Header.Set("Authorization", token)

	resp, err := client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return 0, nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return 0, nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
	}
	return resp.StatusCode, body, nil
}
