package v1

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/doc_audit_rest/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
)

type TasksGetter interface {
	Tasks() TaskInterface
}

type TaskInterface interface {
	List(ctx context.Context, opts *v1.ApplyListOptions) (*v1.ApplyList, error)
}

type task struct {
	base   *url.URL
	client *http.Client
}

func newTask(c *docAudit) *task {
	b := *c.base
	b.Path = path.Join(b.Path, "tasks")
	return &task{base: &b, client: c.client}
}

// List implements TaskInterface.
func (c *task) List(ctx context.Context, opts *v1.ApplyListOptions) (*v1.ApplyList, error) {
	// create http request
	b := *c.base
	if opts != nil {
		b.RawQuery = queryForApplyListOptions(opts).Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.String(), http.NoBody)
	if err != nil {
		// TODO: Define errorcode
		return nil, err
	}
	if t, err := interception.BearerTokenFromContextCompatible(ctx); err == nil {
		req.Header.Add("Authorization", "Bearer "+t)
	}

	// send http request
	resp, err := c.client.Do(req)
	if err != nil {
		// TODO: Define errorcode
		return nil, err
	}
	defer resp.Body.Close()

	// process http response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		// TODO: Define errorcode
		return nil, err
	}

	// parse http response
	var applyList v1.ApplyList
	if err := json.Unmarshal(body, &applyList); err != nil {
		// TODO: Define errorcode
		return nil, err
	}

	return &applyList, nil
}
