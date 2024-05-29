package impl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_view"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDataViewDriven  初次迁移过来
func NewDataViewDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataViewHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) DeleteRelated(ctx context.Context, req *driven.DeleteRelatedReq) error {
	errorMsg := "dataViewDriven DeleteRelated"
	log.WithContext(ctx).Infof(errorMsg+" req: %+v", *req)

	if req.Empty() {
		return nil
	}

	url := fmt.Sprintf("%s/api/internal/data-view/v1/subject-domain/logic-view/related", d.baseURL)
	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, req.Reader())
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"http.NewRequest", zap.Error(err))
		return errorcode.Detail(errorcode.CascadeDeleteSubjectDomainViewRelatedError, err.Error())
	}
	resp, err := d.httpClient.Do(request)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"client.Do error", zap.Error(err))
		return errorcode.Detail(errorcode.CascadeDeleteSubjectDomainViewRelatedError, err.Error())
	}
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"io.ReadAll", zap.Error(err))
		return errorcode.Detail(errorcode.CascadeDeleteSubjectDomainViewRelatedError, err.Error())
	}

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		res := new(errorcode.ErrorCodeFullInfo)
		if err = jsoniter.Unmarshal(body, res); err != nil {
			log.WithContext(ctx).Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
			return errorcode.Detail(errorcode.CascadeDeleteSubjectDomainViewRelatedError, err.Error())
		}
		log.WithContext(ctx).Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
		return errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
	} else {
		log.WithContext(ctx).Error(errorMsg+"http status error", zap.String("status", resp.Status))
		return errorcode.Desc(errorcode.CascadeDeleteSubjectDomainViewRelatedError)
	}
}

func (d *DrivenImpl) QueryViewCount(ctx context.Context, flag string, id ...string) (*driven.QueryViewDetailBySubjectIDResp, error) {
	path := "/api/internal/data-view/v1/subject-domain/logical-view/precision"
	args := driven.QueryViewDetailBySubjectIDReq{
		Flag: flag,
		ID:   id,
	}
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.QueryViewDetailBySubjectIDResp](ctx, d.httpClient, http.MethodGet, url, args)
	if err != nil {
		return nil, err
	}
	return &resp, err
}

func (d *DrivenImpl) QueryViewCountInMap(ctx context.Context, flag string, id ...string) (map[string]int64, error) {
	results := make(map[string]int64)
	resp, err := d.QueryViewCount(ctx, flag, id...)
	if err != nil {
		return results, err
	}
	for _, v := range resp.RelationNum {
		if v.RelationViewNum <= 0 {
			continue
		}
		results[v.SubjectDomainID] = v.RelationViewNum
	}
	return results, nil
}

func (d *DrivenImpl) QueryViewFieldInfo(ctx context.Context, id ...string) ([]*driven.SubjectFormViewInfo, error) {
	path := "/api/internal/data-view/v1/subject-domain/logic-view/fields"
	args := driven.GetRelatedFieldInfoReq{
		IDs: strings.Join(id, ","),
	}
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.GetRelatedFieldInfoResp](ctx, d.httpClient, http.MethodGet, url, args)
	if err != nil {
		return nil, err
	}
	return resp.Data, err
}
