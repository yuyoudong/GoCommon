package v1

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/anyrobot/uniquery/v1"
	meta_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/base"
)

type DebuggingRoundTripper struct {
	// underlying round tripper
	rt http.RoundTripper

	t *testing.T
}

// RoundTrip implements http.RoundTripper.
func (rt *DebuggingRoundTripper) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	rt.t.Logf("%s %s", req.Method, req.URL)

	var buf bytes.Buffer

	// log request header
	buf.Reset()
	for k, values := range req.Header {
		for _, v := range values {
			fmt.Fprintf(&buf, "  %s: %s\n", k, v)
		}
	}
	rt.t.Logf("Request Headers:\n%s", &buf)

	// log request body
	requestBody, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, fmt.Errorf("backup request body fail: %w", err)
	}
	req.Body.Close()
	req.Body = io.NopCloser(bytes.NewReader(requestBody))
	rt.t.Logf("Request Body: %s", requestBody)

	start := time.Now()
	resp, err = rt.rt.RoundTrip(req)
	duration := time.Since(start)
	rt.t.Logf("Response Status: %s in %d milliseconds", resp.Status, duration.Milliseconds())

	// log response header
	buf.Reset()
	for k, values := range req.Header {
		for _, v := range values {
			fmt.Fprintf(&buf, "  %s: %s\n", k, v)
		}
	}
	rt.t.Logf("Response Headers:\n%s", &buf)

	// log response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("backup response body fail: %w", err)
	}
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(responseBody))
	rt.t.Logf("Response Body: %s", responseBody)

	return
}

var _ http.RoundTripper = &DebuggingRoundTripper{}

func TestGet(t *testing.T) {
	const (
		host       = "http://10.4.119.160"
		dataViewID = "514940169606948879"
	)

	var (
		ctx = context.Background()
	)

	base.Service.AnyRobotHost = host

	c, err := NewClientForBaseService(&http.Client{Transport: &DebuggingRoundTripper{rt: http.DefaultTransport, t: t}})
	if err != nil {
		t.Fatal(err)
	}

	q := &v1.DataViewQuery{
		Filters: &v1.DataViewQueryFilters{
			Operation: "==",
			Field:     "Body.FieldType",
			Value:     "resource_operation",
			ValueFrom: v1.ValueFromConst,
		},
		// Start:  &meta_v1.TimestampUnixMilli{Time: time.Date(2024, 7, 5, 9, 40, 00, 0, time.Local)},
		// End:    &meta_v1.TimestampUnixMilli{Time: time.Date(2024, 7, 5, 9, 50, 00, 0, time.Local)},
		Format: v1.DataViewQueryOriginal,
		Offset: 10,
		Limit:  10000,
	}

	r, err := c.DataViews().Get(ctx, []string{dataViewID}, q)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("total: %v, len(data): %d", r.Datas[0].Total, len(r.Datas[0].Values))
	for i, v := range r.Datas[0].Values {
		t.Logf("%2d: %v", i, v.Timestamp)
	}
}

type httpRequestAssertionRoundTripper struct {
	// want http method
	method string
	// want http url
	url *url.URL
	// want http body
	body []byte

	assertions *assert.Assertions
	// underlying
	rt http.RoundTripper
}

// RoundTrip implements http.RoundTripper.
func (rt *httpRequestAssertionRoundTripper) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	// cache request body
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, fmt.Errorf("cache request body fail: %w", err)
	}
	req.Body.Close()
	req.Body = io.NopCloser(bytes.NewReader(body))

	// assert method
	rt.assertions.Equal(rt.method, req.Method, "Method")
	// assert url
	rt.assertions.Equal(rt.url, req.URL, "URL")
	// assert body
	rt.assertions.JSONEq(string(rt.body), string(body), "Body")

	resp, err = rt.rt.RoundTrip(req)
	return
}

var _ http.RoundTripper = &httpRequestAssertionRoundTripper{}

type httpResponseRoundTripper struct {
	response *http.Response
	err      error
}

// RoundTrip implements http.RoundTripper.
func (rt *httpResponseRoundTripper) RoundTrip(*http.Request) (resp *http.Response, err error) {
	return rt.response, rt.err
}

var _ http.RoundTripper = &httpResponseRoundTripper{}

var (
	//go:embed testdata/request.json
	requestJSON []byte
	//go:embed testdata/response.json
	responseJSON []byte
)

func TestDataViews_Get(t *testing.T) {
	// testdata
	const (
		anyrobotHost = "https://testing.example.org/anyrobot"
		dataViewID   = "514940169606948879"
	)
	var (
		ctx = context.Background()

		time_20240705_094000 = time.Date(2024, 7, 5, 9, 40, 0, 0, time.Local)
		time_20240705_095000 = time.Date(2024, 7, 5, 9, 50, 0, 0, time.Local)
	)

	var rt http.RoundTripper
	rt = &httpResponseRoundTripper{
		response: &http.Response{
			Status:     http.StatusText(http.StatusOK),
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(responseJSON)),
		},
	}
	// 验证 DataViewClient 发送符合期望的 HTTP Request
	rt = &httpRequestAssertionRoundTripper{
		method: http.MethodPost,
		url: &url.URL{
			Scheme: "https",
			Host:   "testing.example.org",
			Path:   "/anyrobot/api/uniquery/v1/data-views/514940169606948879",
		},
		body:       requestJSON,
		assertions: assert.New(t),
		rt:         rt,
	}

	c := &DataViewClient{
		base: &url.URL{
			Scheme: "https",
			Host:   "testing.example.org",
			Path:   "/anyrobot/api/uniquery/v1/data-views",
		},
		client: &http.Client{
			Transport: &httpRequestAssertionRoundTripper{
				method: http.MethodPost,
				url: &url.URL{
					Scheme: "https",
					Host:   "testing.example.org",
					Path:   "/anyrobot/api/uniquery/v1/data-views/514940169606948879",
				},
				body:       requestJSON,
				assertions: assert.New(t),
				rt:         rt,
			},
		},
	}

	q := &v1.DataViewQuery{
		Filters: &v1.DataViewQueryFilters{
			Operation: "==",
			Field:     "Body.FieldType",
			Value:     "resource_operation",
			ValueFrom: v1.ValueFromConst,
		},
		Start:  &meta_v1.TimestampUnixMilli{Time: time_20240705_094000},
		End:    &meta_v1.TimestampUnixMilli{Time: time_20240705_095000},
		Format: v1.DataViewQueryOriginal,
		Offset: 20,
		Limit:  20,
	}

	r, err := c.Get(ctx, []string{dataViewID}, q)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, r.Datas[0].Total, "15", "datas[0].total")
	assert.Equal(t, len(r.Datas[0].Values), 10, "datas[0].total | length")
}
