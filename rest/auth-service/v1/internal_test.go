package v1

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
)

func TestAuthServiceInternalV1Client_ListPolicies(t *testing.T) {
	const (
		baseURL       = "http://10.4.133.148/api/internal/auth-service/v1"
		applicationID = "9e2b36c8-53b2-4b66-9659-10cf1e4220ba"
		userID        = "41646000-5329-11ef-9021-629b89708d2f"
	)

	base, _ := url.Parse(baseURL)

	client := AuthServiceInternalV1Client{base: base, client: http.DefaultClient}

	opts := &v1.PolicyListOptions{Subjects: []v1.Subject{
		// {Type: v1.SubjectAPP, ID: applicationID},
		// {Type: v1.SubjectUser, ID: userID},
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
