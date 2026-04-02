package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/django16888/learngo/api/chatpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:50051", "server address")
	user := flag.String("user", "client", "client username")
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connect %s: %v", *addr, err)
	}
	defer conn.Close()

	client := chatpb.NewChatServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	stream, err := client.Chat(ctx)
	if err != nil {
		log.Fatalf("open chat stream: %v", err)
	}

	// Bidirectional streaming requires independent send/receive loops.
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 1; i <= 3; i++ {
			msg := &chatpb.ChatMessage{
				User:       *user,
				Text:       fmt.Sprintf("hello %d", i),
				SentAtUnix: time.Now().Unix(),
			}
			if err := stream.Send(msg); err != nil {
				log.Printf("send message failed: %v", err)
				return
			}
			log.Printf("client sent: %q", msg.GetText())
			time.Sleep(700 * time.Millisecond)
		}
		if err := stream.CloseSend(); err != nil {
			log.Printf("close send failed: %v", err)
		}
	}()

	go func() {
		defer wg.Done()
		for {
			reply, err := stream.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Printf("receive server message failed: %v", err)
				return
			}
			log.Printf("server says: %q at %d", reply.GetText(), reply.GetSentAtUnix())
		}
	}()

	wg.Wait()
	log.Println("chat completed")
}
