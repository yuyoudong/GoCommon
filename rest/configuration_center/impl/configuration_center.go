package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/access_control"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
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

func NewConfigurationCenterDriven(client *http.Client, configurationCenterUrl string) configuration_center.ConfigurationCenterDriven {
	return &ConfigurationCenterDriven{
		client:  client,
		baseURL: configurationCenterUrl,
	}
}

func (c *ConfigurationCenterDriven) HasAccessPermission(ctx context.Context, uid string, accessType access_control.AccessType, resource access_control.Resource) (bool, error) {
	var err error
	ctx, span := af_trace.StartInternalSpan(ctx)
	defer func() { af_trace.TelemetrySpanEnd(span, err) }()
	urlStr := fmt.Sprintf("http://%s/api/configuration-center/v1/access-control", c.baseURL)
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

	urlStr := fmt.Sprintf("http://%s/api/configuration-center/v1/roles/%s/%s", c.baseURL, rid, uid)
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
