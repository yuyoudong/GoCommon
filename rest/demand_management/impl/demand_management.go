package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/demand_management"
	"fmt"
	"net/http"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDataViewDriven  初次迁移过来
func NewDemandManagementDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DemandManagementHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) GetShareApply(ctx context.Context, req *driven.GetShareApplyReq) (*driven.GetShareApplyResp, error) {
	path := "/api/demand-management/v1/share-apply"

	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.GetShareApplyResp](ctx, d.httpClient, http.MethodGet, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}

func (d *DrivenImpl) GetUserShareApplyResource(ctx context.Context, req *driven.UserShareApplyResourceReq) (*driven.UserShareApplyResourceResp, error) {
	path := fmt.Sprintf("/api/demand-management/v1/share-apply/user-resources?type=%d&user_id=%s", req.Type, req.UserId)

	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.UserShareApplyResourceResp](ctx, d.httpClient, http.MethodGet, url, req)
	if err != nil {
		return nil, err
	}
	return &resp, err
}
