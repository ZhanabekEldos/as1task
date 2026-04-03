package usecase

import (
	"context"
	"errors"

	"order-service/internal/domain"
)

var ErrPaymentUnavailable = errors.New("payment service unavailable")

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id string, status string) error
	GetByIdempotencyKey(ctx context.Context, key string) (*domain.Order, error)
	GetRecent(ctx context.Context, limit int) ([]*domain.Order, error)
}

type PaymentAuthorizationResult struct {
	Status        string
	TransactionID string
}

type PaymentClient interface {
	Authorize(ctx context.Context, orderID string, amount int64) (*PaymentAuthorizationResult, error)
}

type CreateOrderInput struct {
	CustomerID     string
	ItemName       string
	Amount         int64
	IdempotencyKey string
}

type OrderUseCase interface {
	CreateOrder(ctx context.Context, input CreateOrderInput) (*domain.Order, error)
	GetOrderByID(ctx context.Context, id string) (*domain.Order, error)
	CancelOrder(ctx context.Context, id string) (*domain.Order, error)
	GetRecentOrders(ctx context.Context, limit int) ([]*domain.Order, error)
}
