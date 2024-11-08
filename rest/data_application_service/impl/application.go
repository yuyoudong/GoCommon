package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"go.uber.org/zap"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/data_application_service/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	driven "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/data_application_service"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

type DrivenImpl struct {
	baseURL    string
	httpClient *http.Client
}

// NewDrivenImpl  指标管理
func NewDrivenImpl(httpClient *http.Client) driven.Driven {
	return &DrivenImpl{
		baseURL:    base.Service.DataApplicationServiceHost,
		httpClient: httpClient,
	}
}

// Service implements data_application_service.Driven.
func (d *DrivenImpl) Service(ctx context.Context, id string) (*v1.Service, error) {
	url := fmt.Sprintf("%s/api/data-application-service/v1/services/%s", d.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}
	// authorization
	interception.SeAuthorizationIfEmpty(ctx, req.Header)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errorcode.NewGetApplicationFailure(id, resp.StatusCode, body)
	}

	result := &v1.Service{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, errorcode.Detail(errorcode.UnmarshalResponseError, map[string]any{"statusCode": resp.StatusCode, "body": json.RawMessage(body)})
	}

	return result, nil
}

func (d DrivenImpl) QueryDomainServices(ctx context.Context, flag string, isOperator bool, id ...string) (*driven.QueryDomainServicesResp, error) {
	path := "/api/data-application-service/internal/v1/stats/subject-relation-count"
	args := driven.QueryDomainServicesArgs{
		Flag:       flag,
		IsOperator: isOperator,
		ID:         id,
	}
	url := d.baseURL + path
	//处理参数
	resp, err := base.Call[driven.QueryDomainServicesResp](ctx, d.httpClient, http.MethodPost, url, args)
	if err != nil {
		return nil, err
	}
	return &resp, err
}

func (d DrivenImpl) QueryDomainApplicationServiceCountMap(ctx context.Context, flag string, isOperator bool, id ...string) (map[string]int64, error) {
	result := make(map[string]int64)
	resp, err := d.QueryDomainServices(ctx, flag, isOperator, id...)
	if err != nil {
		return result, err
	}
	for _, node := range resp.RelationNum {
		if node.RelationServiceNum <= 0 {
			continue
		}
		result[node.SubjectDomainID] = node.RelationServiceNum
	}
	return result, nil
}

// ServiceOwnerID implements data_application_service.Driven.
func (d *DrivenImpl) ServiceOwnerID(ctx context.Context, id string) (string, error) {
	// return base.Call[string](ctx, d.httpClient, http.MethodGet, fmt.Sprintf("%s/api/data-application-service/internal/v1/services/%s/owner_id", d.baseURL, id), nil)
	url := fmt.Sprintf("%s/api/data-application-service/internal/v1/services/%s/owner_id", d.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		log.Error("create http request fail", zap.Error(err))
		return "", errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return "", errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("read http response body fail", zap.Error(err))
		return "", errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		log.Error("get user roles fail", zap.Int("statusCode", resp.StatusCode), zap.ByteString("body", body))
		return "", errorcode.Detail(errorcode.UsersRolesFailure, map[string]any{"statusCode": resp.StatusCode, "body": json.RawMessage(body)})
	}

	var ownerID string
	if err := json.Unmarshal(body, &ownerID); err != nil {
		log.Error("decode response body fail", zap.Error(err), zap.ByteString("body", body))
		return "", errorcode.Detail(errorcode.UnmarshalResponseError, map[string]any{"statusCode": resp.StatusCode, "body": json.RawMessage(body)})
	}

	return ownerID, nil
}
func (d *DrivenImpl) GetServicesDataView(ctx context.Context, serviceId string) (*driven.GetServicesDataViewRes, error) {
	errorMsg := "ApplicationServiceDriven GetServicesDataView "
	url := d.baseURL + "/api/data-application-service/frontend/v1/services/" + serviceId + "/data-view"
	res := &driven.GetServicesDataViewRes{}
	log.Infof(errorMsg+" url:%s \n ", url)
	err := base.CallWithTokenNoCode(ctx, d.httpClient, errorMsg, http.MethodGet, url, nil, res)
	if err != nil {
		return res, err
	}
	return res, nil
}
func (d *DrivenImpl) GetDataViewServices(ctx context.Context, dataViewId string) (*driven.GetDataViewServicesRes, error) {
	errorMsg := "ApplicationServiceDriven GetDataViewServices "
	url := d.baseURL + "/api/data-application-service/frontend/v1/data-view/" + dataViewId + "/services"
	res := &driven.GetDataViewServicesRes{}
	log.Infof(errorMsg+" url:%s \n ", url)
	err := base.CallWithTokenNoCode(ctx, d.httpClient, errorMsg, http.MethodGet, url, nil, res)
	if err != nil {
		return res, err
	}
	return res, nil
}

func (d *DrivenImpl) InternalGetServiceDetail(ctx context.Context, id string) (*v1.Service, error) {
	errorMsg := "ApplicationServiceDriven GetDataViewServices "
	url := d.baseURL + "/api/internal/data-application-service/v1/services/" + id
	res := &v1.Service{}
	log.Infof(errorMsg+" url:%s \n ", url)
	err := base.CallWithTokenNoCodeInternal(ctx, d.httpClient, errorMsg, http.MethodGet, url, nil, res)
	if err != nil {
		return res, err
	}
	return res, nil
}

// GetServiceTotalCount 获取接口服务总数
func (d *DrivenImpl) GetServiceTotalCount(ctx context.Context) (count int64, err error) {
	// 构建请求URL
	url := d.baseURL + "/api/internal/data-application-service/v1/services/count"
	// 创建请求
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Error("GetTotalCount http.NewRequest", zap.Error(err))
		return
	}
	// 发送请求
	resp, err := d.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		log.Error("GetTotalCount (*http.Client).Get", zap.Error(err))
		return
	}
	// 请求状态未成功
	if resp.StatusCode != http.StatusOK {
		// 解析错误响应
		errResBody, perr := util.ParseResBody[errorcode.ErrorCodeFullInfo](resp)
		if perr != nil {
			log.Error("GetTotalCount util.ParseResBody ", zap.Error(perr))
			err = perr
			return
		}
		// 返回错误响应
		log.Error("HTTP Request failed: ", zap.Error(errResBody))
		err = errResBody
		return
	}
	// 解析成功响应
	body, err := util.ParseResBody[int64](resp)
	if err != nil {
		log.Error("GetTotalCount util.ParseResBody ", zap.Error(err))
	} else {
		count = *body
	}
	return
}
