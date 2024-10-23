package impl

import (
	"context"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/util"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func (c *ConfigurationCenterDriven) GetDepartmentsByCode(ctx context.Context, orgCode string) (*configuration_center.DepartmentInternal, error) {
	urlStr := fmt.Sprintf("%s/api/configuration-center/v1/objects/%s", c.baseURL, orgCode)
	request, _ := http.NewRequest("GET", urlStr, nil)
	resp, err := c.client.Do(request)
	if err != nil {
		log.WithContext(ctx).Errorf("ConfigurationCenterDriven GetDepartmentsByCode client.Do error, %v", err)
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithContext(ctx).Errorf("ConfigurationCenterDriven GetDepartmentsByCode io.ReadAll error, %v", err)
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err)
	}
	var dept *configuration_center.DepartmentInternal
	if resp.StatusCode != http.StatusOK {
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, util.BytesToString(body))
	}
	if err = json.Unmarshal(body, dept); err != nil {
		log.WithContext(ctx).Errorf("ConfigurationCenterDriven GetDepartmentsByCode json.Unmarshal error, %v", err)
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err)
	}
	return dept, nil
}

func (c *ConfigurationCenterDriven) GetDepartments(ctx context.Context, orgCodes []string) ([]*configuration_center.DepartmentInternal, error) {
	val := url.Values{
		"type":             []string{"organization,department"},
		"limit":            []string{"0"},
		"is_attr_returned": []string{"true"},
	}
	if len(orgCodes) > 0 {
		val.Add("ids", strings.Join(orgCodes, ","))
		val.Add("is_all", "false")
	}
	urlStr := fmt.Sprintf("%s/api/configuration-center/v1/objects/internal?%s", c.baseURL, val.Encode())
	request, _ := http.NewRequest("GET", urlStr, nil)
	resp, err := c.client.Do(request)
	if err != nil {
		log.WithContext(ctx).Errorf("GetDepartments GetDepartments client.Do error, %v", err)
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithContext(ctx).Errorf("DrivenConfigurationCenter GetDepartments io.ReadAll error, %v", err)
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err)
	}
	var depts configuration_center.QueryDepartmentPageResp
	if resp.StatusCode != http.StatusOK {
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, util.BytesToString(body))
	}
	if err = json.Unmarshal(body, &depts); err != nil {
		log.WithContext(ctx).Errorf("DrivenConfigurationCenter GetDepartments json.Unmarshal error, %v", err)
		return nil, errorcode.Detail(errorcode.GetDepartmentPrecision, err)
	}
	return depts.Entries, nil
}
