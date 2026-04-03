package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"order-service/internal/domain"
)

var ErrOrderNotFound = errors.New("order not found")

type orderUseCase struct {
	repo          OrderRepository
	paymentClient PaymentClient
}

func NewOrderUseCase(repo OrderRepository, paymentClient PaymentClient) OrderUseCase {
	return &orderUseCase{
		repo:          repo,
		paymentClient: paymentClient,
	}
}

func (u *orderUseCase) CreateOrder(ctx context.Context, input CreateOrderInput) (*domain.Order, error) {
	if input.CustomerID == "" {
		return nil, errors.New("customer_id is required")
	}
	if input.ItemName == "" {
		return nil, errors.New("item_name is required")
	}
	if input.Amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	if input.IdempotencyKey != "" {
		existing, err := u.repo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
		if err == nil && existing != nil {
			return existing, nil
		}
	}

	order := &domain.Order{
		ID:         uuid.NewString(),
		CustomerID: input.CustomerID,
		ItemName:   input.ItemName,
		Amount:     input.Amount,
		Status:     domain.OrderStatusPending,
		CreatedAt:  time.Now(),
	}
	if input.IdempotencyKey != "" {
		order.IdempotencyKey = &input.IdempotencyKey
	}

	if err := u.repo.Create(ctx, order); err != nil {
		return nil, err
	}

	result, err := u.paymentClient.Authorize(ctx, order.ID, order.Amount)
	if err != nil {
		_ = u.repo.UpdateStatus(ctx, order.ID, domain.OrderStatusFailed)
		order.Status = domain.OrderStatusFailed
		return order, ErrPaymentUnavailable
	}

	switch result.Status {
	case "Authorized":
		order.Status = domain.OrderStatusPaid
	case "Declined":
		order.Status = domain.OrderStatusFailed
	default:
		order.Status = domain.OrderStatusFailed
	}

	if err := u.repo.UpdateStatus(ctx, order.ID, order.Status); err != nil {
		return nil, err
	}

	return order, nil
}

func (u *orderUseCase) GetOrderByID(ctx context.Context, id string) (*domain.Order, error) {
	if id == "" {
		return nil, errors.New("order id is required")
	}
	order, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

func (u *orderUseCase) CancelOrder(ctx context.Context, id string) (*domain.Order, error) {
	order, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrOrderNotFound
	}

	if order.Status != domain.OrderStatusPending {
		return nil, errors.New("only pending orders can be cancelled")
	}

	if err := u.repo.UpdateStatus(ctx, id, domain.OrderStatusCancelled); err != nil {
		return nil, err
	}
	order.Status = domain.OrderStatusCancelled
	return order, nil
}

func (u *orderUseCase) GetRecentOrders(ctx context.Context, limit int) ([]*domain.Order, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return u.repo.GetRecent(ctx, limit)
}
