package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_view"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDataViewDriven TODO  未完待续，这个暂时不能用
func NewDataViewDriven(httpClient *http.Client) data_view.Driven {
	return &DrivenImpl{
		baseURL:    "",
		httpClient: httpClient,
	}
}

func (d DrivenImpl) DeleteRelated(ctx context.Context, subjectDomainId string) error {
	//TODO implement me
	panic("implement me")
}

func (d DrivenImpl) QueryViewCount(ctx context.Context, req *data_view.QueryViewCountReq) (*data_view.QueryViewCountResp, error) {
	//TODO implement me
	panic("implement me")
}

func (d DrivenImpl) QueryViewDetailInMap(ctx context.Context, subjectID []string) (map[string]*data_view.FormViewInfo, error) {
	//TODO implement me
	panic("implement me")
}
