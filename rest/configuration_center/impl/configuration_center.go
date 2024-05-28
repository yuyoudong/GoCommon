package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	af_trace "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
	"errors"
	"fmt"
	jsoniter "github.com/json-iterator/go"
	"go.uber.org/zap"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type ConfigurationCenterDriven struct {
	baseURL string
	client  *http.Client
}

func NewConfigurationCenterDrivenByService(client *http.Client) configuration_center.Driven {
	return &ConfigurationCenterDriven{
		client:  client,
		baseURL: base.Service.ConfigurationCenterHost,
	}
}

func NewConfigurationCenterDriven(client *http.Client, configurationCenterUrl string) configuration_center.Driven {
	return &ConfigurationCenterDriven{
		client:  client,
		baseURL: configurationCenterUrl,
	}
}

func (c *ConfigurationCenterDriven) HasAccessPermission(ctx context.Context, uid string, accessType access_control.AccessType, resource access_control.Resource) (bool, error) {
	var err error
	ctx, span := af_trace.StartInternalSpan(ctx)
	defer func() { af_trace.TelemetrySpanEnd(span, err) }()
	urlStr := fmt.Sprintf("%s/api/configuration-center/v1/access-control", c.baseURL)
	query := map[string]string{
		"access_type": strconv.Itoa(int(accessType.ToInt32())),
		"resource":    strconv.Itoa(int(resource.ToInt32())),
	}
	if uid != "" {
		query["user_id"] = uid
	}
	params := make([]string, 0, len(query))
	for k, v := range query {
		params = append(params, k+"="+v)
	}
	if len(params) > 0 {
		urlStr = urlStr + "?" + strings.Join(params, "&")
	}

	request, _ := http.NewRequest("GET", urlStr, nil)
	request.Header.Set("Authorization", ctx.Value(interception.Token).(string))
	resp, err := c.client.Do(request.WithContext(ctx))
	if err != nil {
		log.WithContext(ctx).Error("DrivenConfigurationCenter HasAccessPermission client.Do error", zap.Error(err))
		return false, errorcode.Detail(errorcode.GetAccessPermissionFailure, err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithContext(ctx).Error("DrivenConfigurationCenter HasAccessPermission io.ReadAll error", zap.Error(err))
		return false, errorcode.Detail(errorcode.GetAccessPermissionFailure, err)
	}
	var has bool
	if resp.StatusCode == http.StatusOK {
		err = jsoniter.Unmarshal(body, &has)
		if err != nil {
			log.WithContext(ctx).Error("DrivenConfigurationCenter HasAccessPermission jsoniter.Unmarshal error", zap.Error(err))
			return false, errorcode.Detail(errorcode.GetAccessPermissionFailure, err)
		}
		return has, nil
	}
	return false, nil
}

func (c *ConfigurationCenterDriven) GetRolesInfo(ctx context.Context, rid, uid string) (bool, error) {
	var err error
	ctx, span := af_trace.StartInternalSpan(ctx)
	defer func() { af_trace.TelemetrySpanEnd(span, err) }()

	errorMsg := "DrivenConfigurationCenter GetRolesInfo "

	urlStr := fmt.Sprintf("%s/api/configuration-center/v1/roles/%s/%s", c.baseURL, rid, uid)
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	request.Header.Set("Authorization", ctx.Value(interception.Token).(string))
	resp, err := c.client.Do(request)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"client.Do error", zap.Error(err))
		return false, errorcode.Detail(errorcode.GetRolesInfo, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithContext(ctx).Error(errorMsg+"io.ReadAll", zap.Error(err))
		return false, errorcode.Detail(errorcode.GetRolesInfo, err.Error())
	}
	var has bool
	if resp.StatusCode == http.StatusOK {
		err = jsoniter.Unmarshal(body, &has)
		if err != nil {
			log.WithContext(ctx).Error(errorMsg+" json.Unmarshal error", zap.Error(err))
			return false, errorcode.Detail(errorcode.GetRolesInfo, err)
		}
		return has, nil
	} else if resp.StatusCode == http.StatusUnauthorized {
		return false, errorcode.Detail(errorcode.GetRolesInfo, errors.New("401 UserNotLogin"))
	} else if resp.StatusCode == http.StatusForbidden {
		return false, errorcode.Detail(errorcode.GetRolesInfo, errors.New("403 UserNotHavePermission"))
	} else {
		log.WithContext(ctx).Error(errorMsg+"http status error", zap.String("status", resp.Status))
		return false, errorcode.Desc(errorcode.GetRolesInfo)
	}
}

// GetInfoSystemsPrecision 批量查询
func (c *ConfigurationCenterDriven) GetInfoSystemsPrecision(ctx context.Context, ids []string) ([]*configuration_center.GetInfoSystemByIdsRes, error) {
	errorMsg := "DrivenConfigurationCenter GetInfoSystemsPrecision "
	urlStr := fmt.Sprintf("%s/api/configuration-center/v1/info-system/precision", c.baseURL)

	params := make([]string, 0, len(ids))
	for _, id := range ids {
		params = append(params, "ids="+id)
	}
	if len(params) > 0 {
		urlStr = urlStr + "?" + strings.Join(params, "&")
	}

	request, _ := http.NewRequest(http.MethodGet, urlStr, nil)
	request.Header.Set("Authorization", ctx.Value(interception.Token).(string))
	resp, err := c.client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	res := make([]*configuration_center.GetInfoSystemByIdsRes, 0)
	if resp.StatusCode == http.StatusOK {
		err = jsoniter.Unmarshal(body, &res)
		if err != nil {
			log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
			return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
		}
		return res, nil
	} else {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			res := new(errorcode.ErrorCodeFullInfo)
			if err = jsoniter.Unmarshal(body, res); err != nil {
				log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
				return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
			}
			log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
			return nil, errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
		} else {
			log.Error(errorMsg+"http status error", zap.String("status", resp.Status))
			return nil, errorcode.Desc(errorcode.GetInfoSystemDetail)
		}
	}
}

// GetDataSourcePrecision 批量查询
func (c *ConfigurationCenterDriven) GetDataSourcePrecision(ctx context.Context, ids []string) ([]*configuration_center.DataSourcesPrecision, error) {
	errorMsg := "DrivenConfigurationCenter GetDataSourcePrecision "
	urlStr := fmt.Sprintf("%s/api/configuration-center/v1/datasource/precision", c.baseURL)

	params := make([]string, 0, len(ids))
	for _, id := range ids {
		params = append(params, "ids="+id)
	}
	if len(params) > 0 {
		urlStr = urlStr + "?" + strings.Join(params, "&")
	}

	request, _ := http.NewRequest(http.MethodGet, urlStr, nil)
	request.Header.Set("Authorization", ctx.Value(interception.Token).(string))
	resp, err := c.client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	res := make([]*configuration_center.DataSourcesPrecision, 0)
	if resp.StatusCode == http.StatusOK {
		err = jsoniter.Unmarshal(body, &res)
		if err != nil {
			log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
			return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
		}
		return res, nil
	} else {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			res := new(errorcode.ErrorCodeFullInfo)
			if err = jsoniter.Unmarshal(body, res); err != nil {
				log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
				return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
			}
			log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
			return nil, errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
		} else {
			log.Error(errorMsg+"http status error", zap.String("status", resp.Status))
			return nil, errorcode.Desc(errorcode.GetInfoSystemDetail)
		}
	}
}

// GetDataSourcesByType 查询数据源
func (c *ConfigurationCenterDriven) GetDataSourcesByType(ctx context.Context, dataBaseType string) ([]*configuration_center.DataSourcePage, error) {
	errorMsg := "DrivenConfigurationCenter GetDataSourcesByType "
	urlStr := fmt.Sprintf("%s/api/configuration-center/v1/datasource?type=%s&limit=2000", c.baseURL, dataBaseType)

	request, _ := http.NewRequest(http.MethodGet, urlStr, nil)
	request.Header.Set("Authorization", ctx.Value(interception.Token).(string))
	resp, err := c.client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	res := make([]*configuration_center.DataSourcePage, 0)
	if resp.StatusCode == http.StatusOK {
		err = jsoniter.Unmarshal(body, &res)
		if err != nil {
			log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
			return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
		}
		return res, nil
	} else {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			res := new(errorcode.ErrorCodeFullInfo)
			if err = jsoniter.Unmarshal(body, res); err != nil {
				log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
				return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
			}
			log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
			return nil, errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
		} else {
			log.Error(errorMsg+"http status error", zap.String("status", resp.Status))
			return nil, errorcode.Desc(errorcode.GetInfoSystemDetail)
		}
	}
}

// GetAllDataSources 查询所有数据源
func (c *ConfigurationCenterDriven) GetAllDataSources(ctx context.Context) ([]*configuration_center.DataSources, error) {
	errorMsg := "DrivenConfigurationCenter GetAllDataSources "
	urlStr := fmt.Sprintf("%s/api/internal/configuration-center/v1/datasource/all", c.baseURL)

	request, _ := http.NewRequest(http.MethodGet, urlStr, nil)
	resp, err := c.client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
	}
	res := make([]*configuration_center.DataSources, 0)
	if resp.StatusCode == http.StatusOK {
		err = jsoniter.Unmarshal(body, &res)
		if err != nil {
			log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
			return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
		}
		return res, nil
	} else {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			res := new(errorcode.ErrorCodeFullInfo)
			if err = jsoniter.Unmarshal(body, res); err != nil {
				log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
				return nil, errorcode.Detail(errorcode.GetInfoSystemDetail, err.Error())
			}
			log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
			return nil, errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
		} else {
			log.Error(errorMsg+"http status error", zap.String("status", resp.Status))
			return nil, errorcode.Desc(errorcode.GetInfoSystemDetail)
		}
	}
}

// GetDepartmentList 获取部门列表，
func (c *ConfigurationCenterDriven) GetDepartmentList(ctx context.Context, reqParam configuration_center.QueryPageReqParam) (res *configuration_center.QueryPageReapParam, err error) {
	errorMsg := "DrivenConfigurationCenter GetDepartmentList "

	token, err := util.GetToken(ctx)
	if err != nil {
		return nil, err
	}
	request, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/api/configuration-center/v1/objects?id=%s&offset=%d&limit=%d", c.baseURL, reqParam.ID, reqParam.Offset, reqParam.Limit), nil)
	request.Header.Set("Authorization", token)

	resp, err := c.client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentList, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentList, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			res := new(errorcode.ErrorCodeFullInfo)
			if err = jsoniter.Unmarshal(body, res); err != nil {
				log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
				return nil, errorcode.Detail(errorcode.GetDepartmentList, err.Error())
			}
			log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
			return nil, errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
		} else {
			log.Error(errorMsg+"http status error", zap.String("status", resp.Status))
			return nil, errorcode.Desc(errorcode.GetDepartmentList)
		}
	}

	res = &configuration_center.QueryPageReapParam{}
	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentList, err.Error())
	}
	return res, nil
}

// GetDepartmentPrecision 获取部门
func (c *ConfigurationCenterDriven) GetDepartmentPrecision(ctx context.Context, ids []string) (res *configuration_center.GetDepartmentPrecisionRes, err error) {
	errorMsg := "DrivenConfigurationCenter GetDepartmentPrecision "

	urlStr := fmt.Sprintf("%s/api/internal/configuration-center/v1/department/precision", c.baseURL)

	params := make([]string, 0, len(ids))
	for _, id := range ids {
		params = append(params, "ids="+id)
	}
	if len(params) > 0 {
		urlStr = urlStr + "?" + strings.Join(params, "&")
	}

	log.Infof(errorMsg+" url:%s \n", urlStr)

	request, _ := http.NewRequest(http.MethodGet, urlStr, nil)

	resp, err := c.client.Do(request.WithContext(ctx))
	if err != nil {
		log.Error(errorMsg+"client.Do error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(errorMsg+"io.ReadAll", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			res := new(errorcode.ErrorCodeFullInfo)
			if err = jsoniter.Unmarshal(body, res); err != nil {
				log.Error(errorMsg+"400 error jsoniter.Unmarshal", zap.Error(err))
				return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
			}
			log.Error(errorMsg+"400 error", zap.String("code", res.Code), zap.String("description", res.Description))
			return nil, errorcode.New(res.Code, res.Description, res.Cause, res.Solution, res.Detail, "")
		} else {
			log.Error(errorMsg+"http status error", zap.String("status", resp.Status))
			return nil, errorcode.Desc(errorcode.GetDepartmentPrecision)
		}
	}

	res = &configuration_center.GetDepartmentPrecisionRes{}
	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err.Error())
	}
	return res, nil
}

func (c *ConfigurationCenterDriven) GetDepartmentByPath(ctx context.Context, paths *configuration_center.GetDepartmentByPathReq) (res *configuration_center.GetDepartmentByPathRes, err error) {
	errorMsg := "DrivenConfigurationCenter GetDepartmentByPath "

	urlStr := fmt.Sprintf("%s/api/internal/configuration-center/v1/department/paths", c.baseURL)

	log.Infof(errorMsg+" url:%s \n req : %v", urlStr, paths)

	statusCode, body, err := base.DOWithToken(ctx, errorMsg, http.MethodPost, urlStr, c.client, paths)
	if err != nil {
		return nil, errorcode.Detail(errorcode.GetDepartmentByPathError, err.Error())
	}

	if statusCode != http.StatusOK {
		return nil, errorcode.Detail(errorcode.GetDepartmentByPathError, base.StatusCodeNotOK(errorMsg, statusCode, body).Error())
	}

	res = &configuration_center.GetDepartmentByPathRes{}
	if err = jsoniter.Unmarshal(body, &res); err != nil {
		log.Error(errorMsg+" json.Unmarshal error", zap.Error(err))
		return nil, errorcode.Detail(errorcode.GetDepartmentByPathError, err.Error())
	}
	return res, nil
}

func (c *ConfigurationCenterDriven) QueryDataGrade(ctx context.Context, id ...string) (map[string]*configuration_center.HierarchyTag, error) {
	//TODO implement me
	panic("implement me")
}
