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
	"strconv"
	"strings"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/anyrobot/uniquery/v1"
)

type DataViewsGetter interface {
	DataViews() DataViewInterface
}

type DataViewInterface interface {
	Get(ctx context.Context, ids []int, query *v1.DataViewQuery) (*v1.ViewUniResponse, error)
}

type DataViewClient struct {
	// anyrobot data-view api endpoint, such as https://anyrobot.example.org/api/uniquery/v1/data-views
	base *url.URL
	// http client
	client *http.Client
}

func NewDataViewClient(base *url.URL, client *http.Client) *DataViewClient {
	return &DataViewClient{base: base, client: client}
}

// Get implements DataViewInterface.
//
// TODO: 识别 AnyRobot 返回的结构化错误
func (c *DataViewClient) Get(ctx context.Context, ids []int, query *v1.DataViewQuery) (result *v1.ViewUniResponse, err error) {
	base := *c.base
	var idsStr []string
	for _, id := range ids {
		idsStr = append(idsStr, strconv.Itoa(id))
	}
	base.Path = path.Join(base.Path, strings.Join(idsStr, ","))

	var body []byte

	if body, err = json.Marshal(query); err != nil {
		return nil, fmt.Errorf("marshal query fail: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base.String(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create http request fail: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Http-Method-Override", "GET")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send http request fail: %w", err)
	}
	defer resp.Body.Close()

	if body, err = io.ReadAll(resp.Body); err != nil {
		return nil, fmt.Errorf("read http response body fail: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status: %s, body: %s", resp.Status, body)
	}

	result = &v1.ViewUniResponse{}
	if err := json.Unmarshal(body, result); err != nil {
		return nil, fmt.Errorf("unmarshal response body fail: %w", err)
	}

	return result, nil
}

var _ DataViewInterface = &DataViewClient{}
