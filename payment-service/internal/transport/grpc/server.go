package grpc

import (
	"context"
	"log"

	paymentpb "github.com/ZhanabekEldos/ap2-generated/payment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"payment-service/internal/usecase"
)

type PaymentServer struct {
	paymentpb.UnimplementedPaymentServiceServer
	paymentUseCase usecase.PaymentUseCase
}

func NewPaymentServer(paymentUseCase usecase.PaymentUseCase) *PaymentServer {
	return &PaymentServer{
		paymentUseCase: paymentUseCase,
	}
}

func (s *PaymentServer) ProcessPayment(
	ctx context.Context,
	req *paymentpb.ProcessPaymentRequest,
) (*paymentpb.ProcessPaymentResponse, error) {
	log.Printf("ProcessPayment called: order_id=%s amount=%d", req.GetOrderId(), req.GetAmount())

	if req.GetOrderId() == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	if req.GetAmount() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be greater than 0")
	}

	createdPayment, err := s.paymentUseCase.CreatePayment(ctx, usecase.CreatePaymentInput{
		OrderID: req.GetOrderId(),
		Amount:  req.GetAmount(),
	})
	if err != nil {
		log.Printf("ProcessPayment failed: %v", err)
		return nil, status.Error(codes.Internal, err.Error())
	}

	log.Printf("ProcessPayment success: payment_id=%s status=%s transaction_id=%s",
		createdPayment.ID,
		createdPayment.Status,
		createdPayment.TransactionID,
	)

	return &paymentpb.ProcessPaymentResponse{
		PaymentId:     createdPayment.ID,
		OrderId:       createdPayment.OrderID,
		TransactionId: createdPayment.TransactionID,
		Amount:        createdPayment.Amount,
		Status:        createdPayment.Status,
		CreatedAt:     timestamppb.New(createdPayment.CreatedAt),
	}, nil
}