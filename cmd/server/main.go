package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"github.com/django16888/learngo/api/chatpb"
	"google.golang.org/grpc"
)

type chatServer struct {
	chatpb.UnimplementedChatServiceServer
}

func (s *chatServer) Chat(stream grpc.BidiStreamingServer[chatpb.ChatMessage, chatpb.ChatMessage]) error {
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("receive client message: %w", err)
		}

		reply := &chatpb.ChatMessage{
			User:       "server",
			Text:       fmt.Sprintf("ack from server to %s: %s", msg.GetUser(), msg.GetText()),
			SentAtUnix: time.Now().Unix(),
		}
		if err := stream.Send(reply); err != nil {
			return fmt.Errorf("send server reply: %w", err)
		}
	}
}

func main() {
	addr := flag.String("addr", ":50051", "listen address")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen on %s: %v", *addr, err)
	}

	grpcServer := grpc.NewServer()
	chatpb.RegisterChatServiceServer(grpcServer, &chatServer{})

	log.Printf("gRPC chat server listening on %s", *addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
