package util

import (
	"encoding/json"
	"io"
	"net/http"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

// ParseResBody 反序列化响应体
func ParseResBody[T any](resp *http.Response) (body *T, err error) {
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	body = new(T)
	err = json.Unmarshal(data, body)
	if err != nil {
		log.Errorf("Response Body: %s\n", string(data))
	}
	return
}
