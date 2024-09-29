package impl

import (
	"context"
	"crypto/tls"
	"net/http"
	"testing"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
)

func TestDrivenImpl_Service(t *testing.T) {
	// testdata
	const (
		baseURL     = "https://10.4.133.148"
		bearerToken = "ory_at_7RJnzhKQ4RFdWM2cHD30ZCrraWD9Jx3ROXr6I_vjr0M.rY5JgKaEjQquR9w84UZw9H5nNXoFqzwt42pfZoVP_gs"
		serviceID   = "4e300e5a-8073-4d84-9b44-9e6028063470"
	)

	// context
	ctx := context.Background()
	ctx = interception.NewContextWithBearerToken(ctx, bearerToken)
	// http client
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	// data-application-service client
	d := &DrivenImpl{baseURL: baseURL, httpClient: c}
	// get service
	s, err := d.Service(ctx, serviceID)
	if err != nil {
		t.Errorf("get service fail: %v", err)
		return
	}

	t.Logf("service: %+v", s)
}
