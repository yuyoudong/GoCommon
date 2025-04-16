package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/test"
)

func TestAuthServiceInternalV1Client_Enforce(t *testing.T) {
	ctx := context.Background()

	// testdata
	var (
		baseURL  = test.ShouldGetenv(t, "TEST_BASE_URL")
		requests = []v1.EnforceRequest{
			{
				Subject: v1.Subject{
					Type: v1.SubjectUser,
					ID:   "93c3270e-d9f3-11ef-80d6-6238c1ff10ce",
				},
				Object: v1.Object{
					Type: v1.ObjectIndicator,
					ID:   "558576462530098376",
				},
				Action: "read",
			},
		}
	)

	base, _ := url.Parse(baseURL)

	client := AuthServiceInternalV1Client{base: base, client: &http.Client{Transport: newDebuggingRoundTripper(http.DefaultTransport, t)}}

	responses, err := client.Enforce(ctx, requests)
	require.NoError(t, err)

	responsesJSON, err := json.MarshalIndent(responses, "", "  ")
	require.NoError(t, err)

	t.Logf("responses: %s", responsesJSON)
}

func TestAuthServiceInternalV1Client_ListPolicies(t *testing.T) {
	// testdata
	var (
		baseURL       = loadRequiredEnv(t, "TEST_BASE_URL")
		applicationID = loadRequiredEnv(t, "TEST_APPLICATION_ID")
		userID        = loadRequiredEnv(t, "TEST_USER_ID")
	)

	base, _ := url.Parse(baseURL)

	client := AuthServiceInternalV1Client{base: base, client: http.DefaultClient}

	opts := &v1.PolicyListOptions{Subjects: []v1.Subject{
		{Type: v1.SubjectAPP, ID: applicationID},
		{Type: v1.SubjectUser, ID: userID},
	}}

	policies, err := client.ListPolicies(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}

	for _, p := range policies {
		t.Logf("policy: %+v", p)
	}
	t.Logf("found %d policies", len(policies))
}

func TestAuthServiceInternalV1Client_ListIndicatorDimensionalRules(t *testing.T) {
	ctx := context.Background()

	// testdata
	var (
		baseURL     = test.ShouldGetenv(t, "TEST_BASE_URL")
		indicatorID = lo.Must(strconv.Atoi(test.ShouldGetenv(t, "TEST_INDICATOR_ID")))
	)

	base, _ := url.Parse(baseURL)

	client := AuthServiceInternalV1Client{base: base, client: &http.Client{Transport: newDebuggingRoundTripper(http.DefaultTransport, t)}}

	opts := &v1.IndicatorDimensionalRuleListOptions{IndicatorID: indicatorID}

	list, err := client.ListIndicatorDimensionalRules(ctx, opts)
	require.NoError(t, err)

	listJSON, err := json.MarshalIndent(list, "", "  ")
	require.NoError(t, err)

	t.Logf("list: %s", listJSON)
}

func loadRequiredEnv(t *testing.T, key string) string {
	t.Helper()

	v, ok := os.LookupEnv(key)
	if !ok {
		t.Skipf("required env %q is missing", key)
	}
	return v
}

type debuggingRoundTripper struct {
	t  *testing.T
	rt http.RoundTripper
}

func newDebuggingRoundTripper(rt http.RoundTripper, t *testing.T) *debuggingRoundTripper {
	return &debuggingRoundTripper{
		t:  t,
		rt: rt,
	}
}

// RoundTrip implements http.RoundTripper.
func (rt *debuggingRoundTripper) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	rt.t.Helper()

	rt.t.Logf("request: %s %s", req.Method, req.URL)
	for k, values := range req.Header {
		for _, v := range values {
			rt.t.Logf("request.header, %s: %s", k, v)
		}
	}
	{
		body, err := io.ReadAll(req.Body)
		require.NoError(rt.t, err)
		req.Body = io.NopCloser(bytes.NewReader(body))
		rt.t.Logf("request, body: %s", body)
	}

	start := time.Now()
	resp, err = rt.rt.RoundTrip(req)
	duration := time.Since(start)

	rt.t.Logf("response: %s %s in %dms", req.Method, req.URL, duration.Milliseconds())
	for k, values := range resp.Header {
		for _, v := range values {
			rt.t.Logf("response.header, %s: %s", k, v)
		}
	}
	{
		body, err := io.ReadAll(resp.Body)
		require.NoError(rt.t, err)
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(body))
		rt.t.Logf("request, body: %s", body)
	}
	return
}

var _ http.RoundTripper = &debuggingRoundTripper{}
