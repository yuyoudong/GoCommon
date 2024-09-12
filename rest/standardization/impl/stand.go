package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/standardization"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"net/http"
	"strings"
)

type StandardizationDriven struct {
	baseURL    string
	httpClient *http.Client
}

func NewDriven(httpClient *http.Client) driven.Driven {
	return &StandardizationDriven{
		baseURL:    base.Service.StandardizationHost,
		httpClient: httpClient,
	}
}

func (s StandardizationDriven) GetDataElementDetailByCode(ctx context.Context, value ...string) ([]*driven.DataResp, error) {
	return s.getDataElementDetail(ctx, driven.CodeType, value...)
}

func (s StandardizationDriven) GetDataElementDetailByID(ctx context.Context, value ...string) ([]*driven.DataResp, error) {
	return s.getDataElementDetail(ctx, driven.IDType, value...)
}

// getDataElementDetail typeCode default：1，id匹配     2，code匹配
func (s StandardizationDriven) getDataElementDetail(ctx context.Context, typeCode int, value ...string) ([]*driven.DataResp, error) {
	path := "/api/standardization/v1/dataelement/query/list"
	args := driven.GetDataElementDetailReq{
		IDS: strings.Join(value, ","),
	}
	if typeCode == driven.CodeType {
		args = driven.GetDataElementDetailReq{
			Codes: strings.Join(value, ","),
		}
	}
	url := s.baseURL + path
	//处理参数
	resp, err := base.Call[base.CommonResponse[[]*driven.DataResp]](ctx, s.httpClient, http.MethodGet, url, args)
	if err != nil {
		return nil, err
	}
	return resp.Data, err
}

func (s *StandardizationDriven) GetStandardDict(ctx context.Context, ids []string) (data map[string]driven.DictResp, err error) {
	errorMsg := "DrivenStandardizationRepo GetStandardDict "
	urlStr := fmt.Sprintf("%s/api/standardization/v1/dataelement/dict/queryByIds", s.baseURL)
	bodyReq := map[string][]string{
		"ids": ids,
	}
	jsonReq, err := jsoniter.Marshal(bodyReq)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+" jsoniter.Marshal error", zap.Error(err))
		return data, errorcode.Detail(errorcode.GetStandardDictError, err.Error())
	}
	log.WithContext(ctx).Infof("errorMsg :%s,urlStr :%s,jsonReq :%s,", errorMsg, urlStr, jsonReq)

	statusCode, body, err := base.DOWithToken(ctx, errorMsg, http.MethodPost, urlStr, s.httpClient, jsonReq)
	if err != nil {
		return nil, errorcode.Detail(errorcode.GetStandardDictError, err.Error())
	}
	if statusCode != http.StatusOK {
		return nil, errorcode.Detail(errorcode.GetStandardDictError, base.StatusCodeNotOK(errorMsg, statusCode, body).Error())
	}

	var standardDetail driven.StandardDictResp
	err = jsoniter.Unmarshal(body, &standardDetail)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return data, errorcode.Detail(errorcode.GetStandardDictError, err.Error())
	}
	data = make(map[string]driven.DictResp)
	// standardDetail to map[string]standardizationbackend.DictResp
	for _, preDict := range standardDetail.Data {
		data[preDict.ID] = preDict
	}
	return

}
