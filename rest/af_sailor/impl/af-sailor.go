package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/af_sailor"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewSailorDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.AfSailorHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) QueryRecLabelList(ctx context.Context, req *driven.QueryRecommendLabelReq) (*driven.SailorResp, error) {
	path := "/api/af-sailor/v1/internal/recommend/label"
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.SailorResp](ctx, d.httpClient, http.MethodPost, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DrivenImpl) StandardConsistency(ctx context.Context, tables []*driven.StandardConsistencyTableInfo) ([][]*driven.StandardConsistencyRespRec, error) {
	path := "/api/af-sailor/v1/internal/recommend/check/code"
	url := d.baseURL + path
	//处理参数
	args := &driven.CommonConsistencyReq{
		Query: tables,
	}
	resp, err := base.POST[driven.SailorCommonResp[driven.SailorCommonRecBody[[]*driven.StandardConsistencyRespRec]]](ctx, d.httpClient, url, args)
	if err != nil {
		return nil, err
	}
	if resp.Code != http.StatusOK {
		return nil, errorcode.Desc(errorcode.CallAfSailorError)
	}
	return resp.Data.Rec, nil
}

func (d *DrivenImpl) IndicatorConsistency(ctx context.Context, indicators []*driven.IndicatorConsistency) ([][]*driven.IndicatorConsistencyRespRec, error) {
	path := "/api/af-sailor/v1/internal/recommend/check/indicator"
	url := d.baseURL + path
	//处理参数
	args := &driven.CommonConsistencyReq{
		Query: indicators,
	}
	resp, err := base.POST[driven.SailorCommonResp[driven.SailorCommonRecBody[[]*driven.IndicatorConsistencyRespRec]]](ctx, d.httpClient, url, args)
	if err != nil {
		return nil, err
	}
	if resp.Code != http.StatusOK {
		return nil, errorcode.Desc(errorcode.CallAfSailorError)
	}
	return resp.Data.Rec, nil
}

func (d *DrivenImpl) QueryBusinessSubjectRec(ctx context.Context, businessSubject []*driven.SailorBusinessSubjectRecReq) ([][]*driven.SailorBusinessSubjectFieldsRecResp, error) {
	path := "/api/af-sailor/v1/internal/recommend/field/subject"
	url := d.baseURL + path
	//处理参数
	args := &driven.CommonConsistencyReq{
		Query: businessSubject,
	}
	resp, err := base.POST[driven.SailorCommonResp[driven.SailorBusinessSubjectRecResp[[]*driven.SailorBusinessSubjectFieldsRecResp]]](ctx, d.httpClient, url, args)
	if err != nil {
		return nil, err
	}
	return resp.Data.Rec, nil
}
