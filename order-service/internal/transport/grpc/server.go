package grpc

import (
	"time"

	orderpb "github.com/ZhanabekEldos/ap2-generated/order"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"order-service/internal/usecase"
)

type OrderServer struct {
	orderpb.UnimplementedOrderServiceServer
	orderUC usecase.OrderUseCase
}

func NewOrderServer(orderUC usecase.OrderUseCase) *OrderServer {
	return &OrderServer{
		orderUC: orderUC,
	}
}

func (s *OrderServer) SubscribeToOrderUpdates(
	req *orderpb.OrderRequest,
	stream orderpb.OrderService_SubscribeToOrderUpdatesServer,
) error {
	if req.GetOrderId() == "" {
		return status.Error(codes.InvalidArgument, "order_id is required")
	}

	ctx := stream.Context()

	order, err := s.orderUC.GetOrderByID(ctx, req.GetOrderId())
	if err != nil {
		return status.Error(codes.NotFound, "order not found")
	}

	lastStatus := order.Status

	if err := stream.Send(&orderpb.OrderStatusUpdate{
		OrderId:   order.ID,
		Status:    order.Status,
		UpdatedAt: timestamppb.New(time.Now()),
	}); err != nil {
		return err
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			currentOrder, err := s.orderUC.GetOrderByID(ctx, req.GetOrderId())
			if err != nil {
				return status.Error(codes.NotFound, "order not found")
			}

			if currentOrder.Status != lastStatus {
				lastStatus = currentOrder.Status

				if err := stream.Send(&orderpb.OrderStatusUpdate{
					OrderId:   currentOrder.ID,
					Status:    currentOrder.Status,
					UpdatedAt: timestamppb.New(time.Now()),
				}); err != nil {
					return err
				}
			}
		}
	}
}