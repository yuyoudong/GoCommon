package v1

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httputil"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/doc_audit_rest/v1"
	meta "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/meta/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
)

type debuggingRoundTripper struct {
	t *testing.T
}

// RoundTrip implements http.RoundTripper.
func (rt *debuggingRoundTripper) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	rt.t.Helper()

	if b, err := httputil.DumpRequestOut(req, true); err != nil {
		rt.t.Errorf("dump http request fail: %v", err)
	} else {
		rt.t.Logf("http request:\n%s", b)
	}

	underlying := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}

	resp, err = underlying.RoundTrip(req)

	if b, err := httputil.DumpResponse(resp, true); err != nil {
		rt.t.Errorf("dump http response fail: %v", err)
	} else {
		rt.t.Logf("http response:\n%s", b)
	}

	return
}

var _ http.RoundTripper = &debuggingRoundTripper{}

func Test_applys_List(t *testing.T) {
	type fields struct {
		base *url.URL
		// client *http.Client
	}
	type args struct {
		ctx  context.Context
		opts *v1.ApplyListOptions
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   *v1.ApplyList
	}{
		{
			fields: fields{
				base: &url.URL{
					Scheme: "https",
					Host:   "10.4.133.148",
					Path:   "/api/doc-audit-rest/v1/doc-audit/applys",
				},
			},
			args: args{
				ctx: interception.NewContextWithBearerToken(context.Background(), "ory_at_GZn1qFxc4VZXe9PYfBbNzcN9yTLRKVj81xtEq3YcMWU.g2Y18vEq43vK7MS7mbGEGsv3f6li8Y4TZnr2F9zn9z4"),
				opts: &v1.ApplyListOptions{
					ListOptions: meta.ListOptions{
						Offset: 10,
						Limit:  10,
					},
					Type: []v1.BizType{
						// "af-data-application-publish",
						// "af-data-catalog-publish",
					},
					// Status: "pass",
				},
			},
			// want: &v1.ApplyList{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &applys{base: tt.fields.base, client: &http.Client{Transport: &debuggingRoundTripper{t: t}}}

			got, err := c.List(tt.args.ctx, tt.args.opts)
			// assert.Equal(t, tt.want, got)
			if assert.NoError(t, err) {
				t.Logf("total count: %d", got.TotalCount)
				for i, a := range got.Entries {
					t.Logf("entries[%d]: %+v", i, a)
				}
			}
		})
	}
}
