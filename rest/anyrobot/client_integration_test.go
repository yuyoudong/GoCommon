//go:build integration

package v1

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/anyrobot/uniquery/v1"
)

func TestClient(t *testing.T) {
	var ctx = context.Background()

	// anyrobot server address
	base := &url.URL{Scheme: "http", Host: "10.4.119.160"}
	// http client
	client := http.DefaultClient

	cs := New(base, client)

	resp, err := cs.UniqueryV1().DataViews().Get(
		ctx,
		[]string{"514940169606948879"},
		&v1.DataViewQuery{
			Filters: &v1.DataViewQueryFilters{
				Operation: "like",
				Field:     "Body.resource_operation.operator.name",
				Value:     "Scarlet",
				ValueFrom: v1.ValueFromConst,
			},
			Offset: 1,
			Limit:  2,
			Format: v1.DataViewQueryOriginal,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !assert.Equal(t, 1, len(resp.Datas)) {
		return
	}

	// datas[0]
	var data = resp.Datas[0]

	assert.Equal(t, "12", data.Total, "datas[0].total")
	assert.NotEmpty(t, data.Values, "datas[0].values")

	// datas[0].values[0]
	var value = data.Values[0]

	assert.Equal(t, time.Date(2024, 8, 23, 9, 26, 6, 788000000, time.UTC).Truncate(time.Millisecond), value.Timestamp, "datas[0].values[0].@timestamp")
	assert.Equal(t, "Info", value.SeverityText, "datas[0].values[0].SeverityText")
}
