package main

import (
	"context"
	"fmt"
	"log"
	"os"

	orderpb "github.com/ZhanabekEldos/ap2-generated/order"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/stream-client <order_id>")
	}

	orderID := os.Args[1]

	conn, err := grpc.NewClient(
		"localhost:50052",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := orderpb.NewOrderServiceClient(conn)

	stream, err := client.SubscribeToOrderUpdates(context.Background(), &orderpb.OrderRequest{
		OrderId: orderID,
	})
	if err != nil {
		log.Fatalf("failed to subscribe: %v", err)
	}

	fmt.Println("Subscribed to order:", orderID)

	for {
		update, err := stream.Recv()
		if err != nil {
			log.Fatalf("stream closed: %v", err)
		}

		fmt.Printf(
			"Order update -> id=%s status=%s updated_at=%s\n",
			update.GetOrderId(),
			update.GetStatus(),
			update.GetUpdatedAt().AsTime().Format("2006-01-02 15:04:05"),
		)
	}
}