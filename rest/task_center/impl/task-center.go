package impl

import (
	"context"
	"fmt"
	"net/http"

	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/task_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewDriven(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.TaskCenterHost,
		httpClient: httpClient,
	}
}

func (d *DrivenImpl) GetTaskDetailById(ctx context.Context, id string) (*driven.GetTaskDetailByIdRes, error) {
	urlStr := fmt.Sprintf("%s/api/task-center/v1/projects/tasks/%s", d.baseURL, id)
	log.Infof("task_center Driven GetTaskDetailById url:%s \n", urlStr)
	res := &driven.GetTaskDetailByIdRes{}
	err := base.CallWithToken(ctx, d.httpClient, "task_center Driven GetTaskDetailById", http.MethodGet, urlStr, nil, res)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (d *DrivenImpl) GetWorkOrderList(ctx context.Context, req *driven.GetWorkOrderListReq) (data *driven.GetWorkOrderListResp, err error) {
	errorMsg := "task_center GetWorkOrderList "
	urlStr := fmt.Sprintf("%s/api/internal/task-center/v1/work-order/list", d.baseURL)
	log.WithContext(ctx).Infof("errorMsg :%s,urlStr :%s", errorMsg, urlStr)
	statusCode, body, err := base.DOWithToken(ctx, errorMsg, http.MethodPost, urlStr, d.httpClient, req)
	if err != nil {
		return nil, errorcode.Detail(errorcode.GetWorkOrderListError, err.Error())
	}
	if statusCode != http.StatusOK {
		return nil, base.StatusCodeNotOK(errorMsg, statusCode, body)
	}
	data = &driven.GetWorkOrderListResp{}
	err = jsoniter.Unmarshal(body, &data)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return data, errorcode.Detail(errorcode.GetWorkOrderListError, err.Error())
	}
	return
}

func (d *DrivenImpl) GetProjectModels(ctx context.Context, id string) (data *driven.ProjectModelInfo, err error) {
	urlStr := fmt.Sprintf("%s/api/internal/task-center/v1/projects/%s/process", d.baseURL, id)
	log.Infof("task_center Driven GetProjectModels url:%s \n", urlStr)
	data, err = base.GET[*driven.ProjectModelInfo](ctx, d.httpClient, urlStr, nil)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (d *DrivenImpl) WorkOrders() driven.WorkOrderInterface {
	return &workOrders{
		baseURL:    d.baseURL + "/api/task-center/v1/work-order",
		httpClient: d.httpClient,
	}
}

func (d *DrivenImpl) GetCatalogTaskStatus(ctx context.Context, req *driven.CatalogTaskStatusReq) (data *driven.CatalogTaskStatusResp, err error) {
	urlStr := fmt.Sprintf("%s/api/internal/task-center/v1/catalog-task-status", d.baseURL)
	args := driven.CatalogTaskStatusReq{
		FormId:    req.FormId,
		FormName:  req.FormName,
		CatalogId: req.CatalogId,
	}
	log.Infof("task_center Driven GetCatalogTaskStatus url:%s \n", urlStr)
	data, err = base.GET[*driven.CatalogTaskStatusResp](ctx, d.httpClient, urlStr, args)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (d *DrivenImpl) GetCatalogTask(ctx context.Context, req *driven.CatalogTaskReq) (data *driven.CatalogTaskResp, err error) {
	urlStr := fmt.Sprintf("%s/api/internal/task-center/v1/catalog-task", d.baseURL)
	args := driven.CatalogTaskStatusReq{
		FormId:    req.FormId,
		FormName:  req.FormName,
		CatalogId: req.CatalogId,
	}
	log.Infof("task_center Driven GetCatalogTask url:%s \n", urlStr)
	data, err = base.GET[*driven.CatalogTaskResp](ctx, d.httpClient, urlStr, args)
	if err != nil {
		return nil, err
	}
	return data, nil
}
