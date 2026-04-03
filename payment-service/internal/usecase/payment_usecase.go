package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"payment-service/internal/domain"
)

type paymentUseCase struct {
	repo PaymentRepository
}

func NewPaymentUseCase(repo PaymentRepository) PaymentUseCase {
	return &paymentUseCase{repo: repo}
}

func (u *paymentUseCase) CreatePayment(ctx context.Context, input CreatePaymentInput) (*domain.Payment, error) {
	if input.OrderID == "" {
		return nil, errors.New("order_id is required")
	}
	if input.Amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	status := domain.PaymentStatusAuthorized
	if input.Amount > 100000 {
		status = domain.PaymentStatusDeclined
	}

	payment := &domain.Payment{
		ID:            uuid.NewString(),
		OrderID:       input.OrderID,
		TransactionID: uuid.NewString(),
		Amount:        input.Amount,
		Status:        status,
		CreatedAt:     time.Now(),
	}

	if err := u.repo.Create(ctx, payment); err != nil {
		return nil, err
	}

	return payment, nil
}

func (u *paymentUseCase) GetPaymentByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	if orderID == "" {
		return nil, errors.New("order id is required")
	}
	return u.repo.GetByOrderID(ctx, orderID)
}
