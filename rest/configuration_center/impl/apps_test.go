package impl

import (
	"context"
	"crypto/tls"
	"net/http"
	"testing"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
)

func TestConfigurationCenterDriven_GetApplication(t *testing.T) {
	const (
		baseURL       = "http://10.4.133.148"
		bearerToken   = "ory_at_nSwFlgunVNOYWq5k_U58BPRxc-mYVtEYy35XGExUlb4.Qrd-0Bw8PtOAJBMMlKvQqtnt9swxgXzzPBhhYFtpVGQ"
		applicationID = "9e2b36c8-53b2-4b66-9659-10cf1e4220ba"
	)

	// context with bearer token
	ctx := interception.NewContextWithBearerToken(context.Background(), bearerToken)
	// http client skipping verifying tls
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	// configuration-center driven
	driven := &ConfigurationCenterDriven{baseURL: baseURL, client: client}

	application, err := driven.GetApplication(ctx, applicationID)
	if err != nil {
		t.Error(err)
		return
	}

	t.Logf("application name: %s", application.Name)
}
