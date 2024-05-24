package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_subject"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDataViewDriven  初次迁移过来
func NewDataViewDriven(httpClient *http.Client) data_subject.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataSubjectHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) GetDataSubjectByPath(ctx context.Context, paths *data_subject.GetDataSubjectByPathReq) (res *data_subject.GetDataSubjectByPathRes, err error) {
	return res, err
}
