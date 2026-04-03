package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"order-service/internal/app"
	"order-service/internal/repository/postgres"
	httptransport "order-service/internal/transport/http"
	"order-service/internal/transport/httpclient"
	"order-service/internal/usecase"
)

func main() {
	dsn := getEnv("ORDER_DB_DSN", "postgres://postgres:postgres@localhost:5433/order_db?sslmode=disable")
	paymentServiceURL := getEnv("PAYMENT_SERVICE_URL", "http://localhost:8081")
	port := getEnv("PORT", "8080")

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

	httpClient := &http.Client{
		Timeout: 2 * time.Second,
	}

	orderRepo := postgres.NewOrderRepository(db)
	paymentClient := httpclient.NewPaymentClient(paymentServiceURL, httpClient)
	orderUC := usecase.NewOrderUseCase(orderRepo, paymentClient)
	handler := httptransport.NewHandler(orderUC)
	router := app.NewRouter(handler)

	log.Printf("order-service listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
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
