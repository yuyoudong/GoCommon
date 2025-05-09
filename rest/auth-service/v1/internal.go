package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/errorcode"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/trace"
)

// auth-service 内部接口的客户端
type AuthServiceInternalV1Interface interface {
	// 策略验证
	Enforce(ctx context.Context, requests []v1.EnforceRequest) (responses []v1.EnforceResponse, err error)
	// 获取权限策略列表
	ListPolicies(ctx context.Context, opts *v1.PolicyListOptions) ([]v1.Policy, error)
	// 获取指标维度规则列表
	ListIndicatorDimensionalRules(ctx context.Context, opts *v1.IndicatorDimensionalRuleListOptions) (*v1.IndicatorDimensionalRuleList, error)
}

type AuthServiceInternalV1Client struct {
	base   *url.URL
	client *http.Client
}

func NewInternalForBase(client *http.Client) (AuthServiceInternalV1Interface, error) {
	base, err := url.Parse(base.Service.AuthServiceHost)
	if err != nil {
		return nil, err
	}
	base.Path = path.Join(base.Path, "/api/internal/auth-service/v1")

	return &AuthServiceInternalV1Client{base: base, client: client}, nil
}

// 策略验证
func (c *AuthServiceInternalV1Client) Enforce(ctx context.Context, requests []v1.EnforceRequest) (responses []v1.EnforceResponse, err error) {
	ctx, span := trace.StartInternalSpan(ctx)
	defer span.End()

	// endpoint
	base := *c.base
	base.Path = path.Join(base.Path, "enforce")
	// body
	reqBody, err := json.Marshal(requests)
	if err != nil {
		// return nil, errorcode.NewErrorForHTTPResponse()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base.String(), bytes.NewReader(reqBody))
	if err != nil {
		return nil, errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errorcode.Detail(errorcode.DoRequestError, err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errorcode.NewErrorForHTTPResponse(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errorcode.Detail(errorcode.ReadResponseError, err.Error())
	}

	if err := json.Unmarshal(body, &responses); err != nil {
		return nil, errorcode.NewUnmarshalResponseError(err, body)
	}

	return
}

// ListPolicies implements AuthServiceInternalV1Interface.
func (c *AuthServiceInternalV1Client) ListPolicies(ctx context.Context, opts *v1.PolicyListOptions) ([]v1.Policy, error) {
	ctx, span := trace.StartInternalSpan(ctx)
	defer span.End()

	// endpoint
	base := *c.base
	// path
	base.Path = path.Join(base.Path, "policies")
	// query
	query := base.Query()
	for _, s := range opts.Subjects {
		query.Add("subject", fmt.Sprintf("%s:%s", s.Type, s.ID))
	}
	for _, o := range opts.Objects {
		query.Add("object", fmt.Sprintf("%s:%s", o.Type, o.ID))
	}
	base.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), http.NoBody)
	if err != nil {
		return nil, errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errorcode.Detail(errorcode.DoRequestError, err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errorcode.Detail(errorcode.ReadResponseError, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errorcode.NewListPoliciesFailure(resp.StatusCode, body)
	}

	var result []v1.Policy
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, errorcode.NewUnmarshalResponseError(err, body)
	}

	return result, nil
}

// 获取指标维度规则列表
func (c *AuthServiceInternalV1Client) ListIndicatorDimensionalRules(ctx context.Context, opts *v1.IndicatorDimensionalRuleListOptions) (*v1.IndicatorDimensionalRuleList, error) {
	ctx, span := trace.StartInternalSpan(ctx)
	defer span.End()

	// endpoint
	base := *c.base
	// path
	base.Path = path.Join(base.Path, "indicator-dimensional-rules")
	// query
	query, err := opts.MarshalQuery()
	if err != nil {
		return nil, err
	}
	base.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), http.NoBody)
	if err != nil {
		return nil, errorcode.Detail(errorcode.PublicInternalError, err.Error())
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errorcode.Detail(errorcode.DoRequestError, err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errorcode.Detail(errorcode.ReadResponseError, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errorcode.NewListPoliciesFailure(resp.StatusCode, body)
	}

	var result v1.IndicatorDimensionalRuleList
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, errorcode.NewUnmarshalResponseError(err, body)
	}

	return &result, nil
}
