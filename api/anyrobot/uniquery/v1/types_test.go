package v1

import (
	_ "embed"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

//go:embed testdata/resp.json
var respJSONBytes []byte

func TestViewUniResponse(t *testing.T) {
	resp := &ViewUniResponse{}
	if err := json.Unmarshal(respJSONBytes, resp); err != nil {
		t.Fatal(err)
	}

	if !assert.Equal(t, 1, len(resp.Datas)) {
		return
	}

	// datas[0]
	var data = resp.Datas[0]

	assert.Equal(t, "8", data.Total, "datas[0].total")
	assert.NotEmpty(t, data.Values, "datas[0].values")

	// datas[0].values[0]
	var value = data.Values[0]

	assert.Equal(t, time.Date(2024, 07, 05, 01, 45, 49, 293000000, time.UTC).Truncate(time.Millisecond), value.Timestamp, "datas[0].values[0].@timestamp")
	assert.Equal(t, "Info", value.SeverityText, "datas[0].values[0].SeverityText")
}
