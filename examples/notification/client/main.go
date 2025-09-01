package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/examples/notification/v1"
)

var address string = "localhost:2887"

func main() {
	flag.StringVar(&address, "address", address, "grpc server address")
	flag.Parse()

	if err := createNotifications(context.Background(), address); err != nil {
		log.Fatal(err)
	}
}

var notifications = []pb.Notification{
	{
		PhoneNumber: "13900001111",
		Message:     "【<a><b>工单名称 0000</b>(gd0000)</a>】<c>距离截止日期仅剩 3 天</c>，请及时处理！",
	},
	{
		PhoneNumber: "13900001111",
		Message:     "【<a><b>工单名称 0000</b>(gd0000)</a>】<c>距离截止日期仅剩 2 天</c>，请及时处理！",
	},
	{
		PhoneNumber: "13900001111",
		Message:     "【<a><b>工单名称 0000</b>(gd0000)</a>】<c>距离截止日期仅剩 1 天</c>，请及时处理！",
	},
	{
		PhoneNumber: "13900001111",
		Message:     "【<a><b>工单名称 0000</b>(gd0000)</a>】已到截止时间，请及时处理！",
	},
}

func createNotifications(ctx context.Context, address string) error {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("create grpc client fail: %w", err)
	}
	defer conn.Close()

	c := pb.NewNotificationServiceClient(conn)

	for _, n := range notifications {
		log.Printf("create notification, phoneNumber: %s, message: %s", n.PhoneNumber, n.Message)
		if _, err := c.Create(ctx, &n); err != nil {
			return fmt.Errorf("create notification fail: %w", err)
		}
	}

	return nil
}
