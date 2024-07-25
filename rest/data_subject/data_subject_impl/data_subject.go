package data_subject_impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_subject"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"net/http"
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

	statusCode, body, err := base.DOWithOutToken(ctx, errorMsg, http.MethodPost, urlStr, d.httpClient, paths)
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
