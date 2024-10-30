package test

import (
	"net/http"
	"net/url"
)

type HTTPRequestSpec struct {
	// Method
	Method string
	// URL
	URL url.URL
	// Header
	Header http.Header
}

func NewHTTPRequest(spec *HTTPRequestSpec) *http.Request {
	// deep copy spec.URL
	u := spec.URL
	// deep copy spec.Header
	header := spec.Header.Clone()

	return &http.Request{
		Method: spec.Method,
		URL:    &u,
		Header: header,
	}
}

// User-Agent
const (
	UserAgentFirefox = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:123.0) Gecko/20100101 Firefox/123.0"
)
