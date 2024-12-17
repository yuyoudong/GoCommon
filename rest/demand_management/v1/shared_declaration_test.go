package v1

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	demand_management_v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/demand_management/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/test"
)

func Test_sharedDeclaration_Status(t *testing.T) {
	// testdata
	var (
		endpoint   = test.ShouldGetenv(t, "TEST_ENDPOINT")
		token      = test.ShouldGetenv(t, "TEST_TOKEN")
		catalogIDs = test.ShouldGetenv(t, "TEST_CATALOG_IDS")

		want = []demand_management_v1.SharedDeclarationStatusResp{
			{CatalogID: "543448131702925014", Status: demand_management_v1.SharedDeclarationNotApplied},
			{CatalogID: "543448201949128406", Status: demand_management_v1.SharedDeclarationApplied},
			{CatalogID: "543448510935115478", Status: demand_management_v1.SharedDeclarationNotApplied},
			{CatalogID: "543448576701802198", Status: demand_management_v1.SharedDeclarationNotApplied},
			{CatalogID: "543448644230096598", Status: demand_management_v1.SharedDeclarationNotApplied},
			{CatalogID: "543448721136854742", Status: demand_management_v1.SharedDeclarationApplied},
			{CatalogID: "543911330638243542", Status: demand_management_v1.SharedDeclarationApplied},
			{CatalogID: "543911727117412054", Status: demand_management_v1.SharedDeclarationApplied},
		}
	)

	// create client
	base, err := url.Parse(endpoint)
	require.NoError(t, err)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	c := New(base, client)

	ctx := context.Background()
	ctx = interception.NewContextWithBearerToken(ctx, token)

	req := &demand_management_v1.SharedDeclarationStatusReq{
		CatalogIDs: strings.Split(catalogIDs, ","),
	}

	got, err := c.SharedDeclaration().Status(ctx, req)
	assert.ElementsMatch(t, got, want)
	assert.NoError(t, err)
}
