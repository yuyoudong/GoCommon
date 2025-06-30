package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/examples/notification/v1"
)

var (
	address string = "localhost:2887"
)

func main() {
	flag.StringVar(&address, "address", address, "listen address")
	flag.Parse()

	ctx := context.Background()
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	if err := listenAndServe(ctx, address); err != nil {
		log.Fatal(err)
	}
}

func listenAndServe(ctx context.Context, address string) error {
	l, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer l.Close()

	s := grpc.NewServer()
	go func() {
		<-ctx.Done()
		log.Print("gracefully stop grpc server")
		s.GracefulStop()
		log.Print("grpc server has been gracefully stopped")
	}()

	pb.RegisterNotificationServiceServer(s, &server{})

	log.Println("grpc is serving on", address)
	return s.Serve(l)
}

type server struct {
	pb.UnimplementedNotificationServiceServer
}

// 创建消息通知
func (s *server) Create(_ context.Context, n *pb.Notification) (result *emptypb.Empty, err error) {
	log.Printf("received request, recipientID: %s, message: %s", n.RecipientID, n.Message)
	return
}

var _ pb.NotificationServiceServer = &server{}
