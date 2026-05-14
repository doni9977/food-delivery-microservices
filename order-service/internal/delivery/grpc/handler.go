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

func mapOrderToPb(order *domain.Order) *pb.OrderResponse {
	var items []*pb.OrderItem
	for _, item := range order.Items {
		items = append(items, &pb.OrderItem{
			ItemId:   item.ItemID,
			Name:     item.Name,
			Quantity: item.Quantity,
			Price:    item.Price,
		})
	}
	return &pb.OrderResponse{
		OrderId:      order.ID,
		UserId:       order.UserID,
		RestaurantId: order.RestaurantID,
		Status:       order.Status,
		Items:        items,
		Total:        order.Total,
		CourierId:    order.CourierID,
	}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.CreateOrder(req.UserId, req.RestaurantId)
	if err != nil {
		return nil, err
	}
	return mapOrderToPb(order), nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.GetOrder(req.OrderId)
	if err != nil {
		return nil, err
	}
	return mapOrderToPb(order), nil
}

func (h *OrderHandler) ListUserOrders(ctx context.Context, req *pb.ListUserOrdersRequest) (*pb.OrderListResponse, error) {
	orders, err := h.useCase.ListUserOrders(req.UserId)
	if err != nil {
		return nil, err
	}
	var res pb.OrderListResponse
	for _, o := range orders {
		res.Orders = append(res.Orders, mapOrderToPb(o))
	}
	return &res, nil
}

func (h *OrderHandler) ListRestaurantOrders(ctx context.Context, req *pb.ListRestaurantOrdersRequest) (*pb.OrderListResponse, error) {
	orders, err := h.useCase.ListRestaurantOrders(req.RestaurantId)
	if err != nil {
		return nil, err
	}
	var res pb.OrderListResponse
	for _, o := range orders {
		res.Orders = append(res.Orders, mapOrderToPb(o))
	}
	return &res, nil
}

func (h *OrderHandler) UpdateOrderStatus(ctx context.Context, req *pb.UpdateOrderStatusRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.UpdateOrderStatus(req.OrderId, req.Status)
	if err != nil {
		return nil, err
	}
	return mapOrderToPb(order), nil
}

func (h *OrderHandler) CancelOrder(ctx context.Context, req *pb.CancelOrderRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.CancelOrder(req.OrderId)
	if err != nil {
		return nil, err
	}
	return mapOrderToPb(order), nil
}

func (h *OrderHandler) AddOrderItem(ctx context.Context, req *pb.AddOrderItemRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.AddOrderItem(req.OrderId, domain.OrderItem{
		ItemID:   req.Item.ItemId,
		Name:     req.Item.Name,
		Quantity: req.Item.Quantity,
		Price:    req.Item.Price,
	})
	if err != nil {
		return nil, err
	}
	return mapOrderToPb(order), nil
}

func (h *OrderHandler) RemoveOrderItem(ctx context.Context, req *pb.RemoveOrderItemRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.RemoveOrderItem(req.OrderId, req.ItemId)
	if err != nil {
		return nil, err
	}
	return mapOrderToPb(order), nil
}

func (h *OrderHandler) CalculateOrderTotal(ctx context.Context, req *pb.CalculateOrderTotalRequest) (*pb.CalculateOrderTotalResponse, error) {
	total, err := h.useCase.CalculateOrderTotal(req.OrderId)
	if err != nil {
		return nil, err
	}
	return &pb.CalculateOrderTotalResponse{Total: total}, nil
}

func (h *OrderHandler) AssignCourier(ctx context.Context, req *pb.AssignCourierRequest) (*pb.OrderResponse, error) {
	order, err := h.useCase.AssignCourier(req.OrderId, req.CourierId)
	if err != nil {
		return nil, err
	}
	return mapOrderToPb(order), nil
}
