package v1

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"testing"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/auth-service/v1"
)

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

func loadRequiredEnv(t *testing.T, key string) string {
	t.Helper()

	v, ok := os.LookupEnv(key)
	if !ok {
		t.Skipf("required env %q is missing", key)
	}
	return v
}
