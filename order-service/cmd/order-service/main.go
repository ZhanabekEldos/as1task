package main

import (
	"context"
	"log"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	orderpb "github.com/ZhanabekEldos/ap2-generated/order"

	"order-service/internal/app"
	"order-service/internal/repository/postgres"
	grpctransport "order-service/internal/transport/grpc"
	grpcclient "order-service/internal/transport/grpcclient"
	httptransport "order-service/internal/transport/http"
	"order-service/internal/usecase"
)

func main() {
	dsn := getEnv("ORDER_DB_DSN", "postgres://postgres:postgres@localhost:5433/order_db?sslmode=disable")
	paymentGRPCAddr := getEnv("PAYMENT_GRPC_ADDR", "localhost:50051")
	httpPort := getEnv("PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "50052")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to connect order db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatalf("failed to ping order db: %v", err)
	}

	orderRepo := postgres.NewOrderRepository(db)

	paymentClient, err := grpcclient.NewPaymentClient(paymentGRPCAddr)
	if err != nil {
		log.Fatalf("failed to create payment grpc client: %v", err)
	}
	defer paymentClient.Close()

	orderUC := usecase.NewOrderUseCase(orderRepo, paymentClient)

	handler := httptransport.NewHandler(orderUC)
	router := app.NewRouter(handler)

	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			log.Fatalf("failed to listen grpc on port %s: %v", grpcPort, err)
		}

		grpcServer := grpc.NewServer()
		orderServer := grpctransport.NewOrderServer(orderUC)

		orderpb.RegisterOrderServiceServer(grpcServer, orderServer)

		log.Printf("order-service gRPC listening on :%s", grpcPort)

		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve order grpc server: %v", err)
		}
	}()

	log.Printf("order-service listening on :%s", httpPort)
	if err := router.Run(":" + httpPort); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}