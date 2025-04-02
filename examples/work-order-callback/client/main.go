package main

import (
	"context"
	"flag"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/examples/work-order-callback"
)

var (
	// 服务端地址
	address string = "unix:///tmp/work-order-callback.sock"
)

func main() {
	flag.StringVar(&address, "address", address, "服务端地址")
	flag.Parse()

	// 创建 grpc 客户端
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// 创建工单回调服务客户端
	c := pb.NewWorkOrderCallbackServiceClient(conn)

	ctx := context.Background()
	event := &pb.WorkOrderApprovedEvent{
		Id:             "ID",
		Type:           "DataAggregation",
		ResponsibleUID: "RESPONSIBLE_UID",
		Description:    "DESCRIPTION",
		Detail: &pb.WorkOrderApprovedEvent_DataAggregation{
			DataAggregation: &pb.DataAggregationDetail{
				DataViewID:         "DATA VIEW ID",
				DatasourceID:       "DATASOURCE ID",
				TargetDatasourceID: "TARGET DATASOURCE ID",
				CollectionMethod:   "COLLECTION METHOD",
				SyncFrequency:      "SYNC FREQUENCY",
			},
		},
	}
	for range 8 {
		if _, err := c.OnApproved(ctx, event); err != nil {
			log.Println("OnApproved failed:", err)
		} else {
			log.Println("OnApproved success")
		}
	}
}
