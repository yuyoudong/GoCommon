package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/examples/work-order-callback"
)

var (
	// 监听的网络
	network string = "tcp"
	// 监听的地址
	address string = "127.0.0.1:8080"
)

// mock 错误，server 按顺序返回这些 error
var mockErrs = []error{
	nil,
	status.Error(codes.InvalidArgument, "FAKE 参数错误"),
	status.Error(codes.Internal, "FAKE 第三方内部错误"),
}

type server struct {
	// 计数器，用来按顺序返回 mockErrs 中的 error
	index int

	pb.UnimplementedWorkOrderCallbackServiceServer
}

func (s *server) OnApproved(ctx context.Context, event *pb.WorkOrderApprovedEvent) (result *emptypb.Empty, err error) {
	log.Printf("OnApproved.Summary, work order id: %s, type: %s, responsible uid: %s, description: %s", event.Id, event.Type, event.ResponsibleUID, event.Description)

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return
	}
	log.Printf("OnApproved.All: %s", eventJSON)

	err = mockErrs[s.index%(len(mockErrs))]
	s.index++
	return
}

func main() {
	flag.StringVar(&network, "network", network, "监听的网络, tcp tcp4 tcp6 unix")
	flag.StringVar(&address, "address", address, "监听的地址")
	flag.Parse()

	// 创建 grpc 服务端
	s := grpc.NewServer()
	go func() {
		ch := make(chan os.Signal, 1)
		defer close(ch)

		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		sig := <-ch
		log.Printf("received signal %s", sig)
		s.GracefulStop()
		log.Print("grpc server has been gracefully stopped")
	}()

	// 注册 grpc 服务
	pb.RegisterWorkOrderCallbackServiceServer(s, &server{})

	// 监听 socket 文件
	log.Println("listen socket", network, address)
	l, err := net.Listen(network, address)
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	log.Println("grpc is serving")
	if err := s.Serve(l); err != nil {
		log.Fatal(err)
	}
}
