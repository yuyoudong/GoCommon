package data_subject_impl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_subject"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewDataViewDriven(httpClient *http.Client) data_subject.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataSubjectHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) GetDataSubjectByPath(ctx context.Context, paths *data_subject.GetDataSubjectByPathReq) (res *data_subject.GetDataSubjectByPathRes, err error) {
	errorMsg := "DataViewDriven GetDataSubjectByPath "

	urlStr := fmt.Sprintf("%s/api/internal/data-subject/v1/subject-domain/paths", d.baseURL)

	log.Infof(errorMsg+" url:%s \n req : %v", urlStr, paths)

	statusCode, body, err := base.DOWithToken(ctx, errorMsg, http.MethodPost, urlStr, d.httpClient, paths)
	if err != nil {
		return nil, errorcode.Detail(errorcode.GetDataSubjectByPathError, err.Error())
	}

	if statusCode != http.StatusOK {
		return nil, errorcode.Detail(errorcode.GetDataSubjectByPathError, base.StatusCodeNotOK(errorMsg, statusCode, body).Error())
	}

	res = &data_subject.GetDataSubjectByPathRes{}
	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDataSubjectByPathError, err.Error())
	}
	return res, nil
}

func (d *DrivenImpl) GetDataSubjectByID(ctx context.Context, ids []string) (res *data_subject.DataSubjectListObject, err error) {
	var u *url.URL
	errorMsg := "DataViewDriven GetDataSubjectByID "

	urlStr := fmt.Sprintf("%s/api/internal/data-subject/v1/subject-domain/precision", d.baseURL)

	u, err = url.Parse(urlStr)
	if err != nil {
		return nil, errorcode.Detail(errorcode.GetDataSubjectByIDError, err.Error())
	}
	u.RawQuery = url.Values{
		"object_id": ids,
	}.Encode()
	log.Infof(errorMsg+" url:%s \n req : %v", u.String())
	statusCode, body, err := base.DOWithToken(ctx, errorMsg, http.MethodGet, u.String(), d.httpClient, nil)
	if err != nil {
		return nil, errorcode.Detail(errorcode.GetDataSubjectByIDError, err.Error())
	}

	if statusCode != http.StatusOK {
		return nil, errorcode.Detail(errorcode.GetDataSubjectByIDError, base.StatusCodeNotOK(errorMsg, statusCode, body).Error())
	}

	res = &data_subject.DataSubjectListObject{}
	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDataSubjectByIDError, err.Error())
	}
	return res, nil
}
