package register

import (
	"context"

	"google.golang.org/grpc"
)

//go:generate protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative service.proto

type DataApplicationServiceGetter interface {
	DataApplicationService() DataApplicationServiceCallbackServiceClient
}

// HollowDataApplicationServiceCallbackServiceClient 是一个空的实现
type HollowDataApplicationServiceCallbackServiceClient struct{}

// Create implements DataApplicationServiceCallbackServiceClient.
func (HollowDataApplicationServiceCallbackServiceClient) Create(ctx context.Context, in *CreateRequest, opts ...grpc.CallOption) (*Result, error) {
	return &Result{SyncFlag: "success", Msg: "hollow implementation"}, nil
}

// Update implements DataApplicationServiceCallbackServiceClient.
func (HollowDataApplicationServiceCallbackServiceClient) Update(ctx context.Context, in *UpdateRequest, opts ...grpc.CallOption) (*Result, error) {
	return &Result{SyncFlag: "success", Msg: "hollow implementation"}, nil
}

// StatusUpdate implements DataApplicationServiceCallbackServiceClient.
func (HollowDataApplicationServiceCallbackServiceClient) StatusUpdate(ctx context.Context, in *StatusUpdateRequest, opts ...grpc.CallOption) (*Result, error) {
	return &Result{SyncFlag: "success", Msg: "hollow implementation"}, nil
}
