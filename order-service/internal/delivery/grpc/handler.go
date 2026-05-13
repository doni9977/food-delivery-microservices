package grpc

import (
	"context"
	"order-service/internal/domain"
	"order-service/pb"
)

type OrderHandler struct {
	pb.UnimplementedOrderServiceServer
	useCase domain.OrderUseCase
}

func NewOrderHandler(uc domain.OrderUseCase) *OrderHandler {
	return &OrderHandler{useCase: uc}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.CreateOrder(req.UserId, req.RestaurantId)
	if err != nil {
		return nil, err
	}

	return &pb.OrderResponse{
		OrderId: order.ID,
		Status:  order.Status,
	}, nil
}
