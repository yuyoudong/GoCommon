package v1

import (
	"net/http"
	"net/url"
	"path"

	uniqueryV1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/anyrobot/uniquery/v1"
)

type Client struct {
	// api endpoint
	base *url.URL
	// http client
	client *http.Client
}

// UniqueryV1 implements Interface.
func (c *Client) UniqueryV1() uniqueryV1.Interface {
	base := *c.base
	base.Path = path.Join(c.base.Path, "uniquery", "v1")
	return uniqueryV1.NewClient(&base, c.client)
}

var _ Interface = &Client{}
