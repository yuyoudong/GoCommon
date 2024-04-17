package impl

import (
	"net/http"
)

type dataViewDriven struct {
	baseURL    string
	httpClient *http.Client
}

// NewDataViewDriven TODO  未完待续
func NewDataViewDriven(httpClient *http.Client) *dataViewDriven {
	return &dataViewDriven{
		baseURL:    "",
		httpClient: httpClient,
	}
}
