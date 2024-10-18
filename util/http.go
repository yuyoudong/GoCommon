package util

import (
	"encoding/json"
	"io"
	"net/http"
)

// ParseResBody 反序列化响应体
func ParseResBody[T any](resp *http.Response) (body *T, err error) {
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	body = new(T)
	err = json.Unmarshal(data, body)
	return
}
