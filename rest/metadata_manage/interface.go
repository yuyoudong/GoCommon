package metadata_manage

import "context"

type Driven interface {
	SendLineage(ctx context.Context, data any) error
}

//region SendLineage

type SendLineageReq struct {
	SendLineageReqBody any `param_type:"body"`
}

type SendLineageResponse struct {
	SendLineageReqBody any `param_type:"body"`
}

//endregion
