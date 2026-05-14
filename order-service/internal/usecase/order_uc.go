package usecase

import (
	"context"
	"github.com/google/uuid"
	"order-service/internal/domain"
)

type orderRepository interface {
	CreateOrder(ctx context.Context, order *domain.Order) error
	GetOrder(ctx context.Context, orderID string) (*domain.Order, error)
	ListUserOrders(ctx context.Context, userID string) ([]*domain.Order, error)
	ListRestaurantOrders(ctx context.Context, restaurantID string) ([]*domain.Order, error)
	UpdateOrderStatus(ctx context.Context, orderID, status string) error
	AddOrderItem(ctx context.Context, orderID string, item domain.OrderItem) error
	RemoveOrderItem(ctx context.Context, orderID, itemID string) error
	AssignCourier(ctx context.Context, orderID, courierID string) error
}

type orderUseCase struct {
	repo orderRepository
}

func NewOrderUseCase(repo orderRepository) domain.OrderUseCase {
	return &orderUseCase{repo: repo}
}

func (uc *orderUseCase) CreateOrder(userID, restaurantID string) (*domain.Order, error) {
	order := &domain.Order{
		ID:           uuid.New().String(),
		UserID:       userID,
		RestaurantID: restaurantID,
		Status:       "PENDING",
	}
	err := uc.repo.CreateOrder(context.Background(), order)
	return order, err
}

func (uc *orderUseCase) GetOrder(orderID string) (*domain.Order, error) {
	return uc.repo.GetOrder(context.Background(), orderID)
}

func (uc *orderUseCase) ListUserOrders(userID string) ([]*domain.Order, error) {
	return uc.repo.ListUserOrders(context.Background(), userID)
}

func (uc *orderUseCase) ListRestaurantOrders(restaurantID string) ([]*domain.Order, error) {
	return uc.repo.ListRestaurantOrders(context.Background(), restaurantID)
}

func (uc *orderUseCase) UpdateOrderStatus(orderID, status string) (*domain.Order, error) {
	err := uc.repo.UpdateOrderStatus(context.Background(), orderID, status)
	if err != nil {
		return nil, err
	}
	return uc.repo.GetOrder(context.Background(), orderID)
}

func (uc *orderUseCase) CancelOrder(orderID string) (*domain.Order, error) {
	return uc.UpdateOrderStatus(orderID, "CANCELLED")
}

func (uc *orderUseCase) AddOrderItem(orderID string, item domain.OrderItem) (*domain.Order, error) {
	err := uc.repo.AddOrderItem(context.Background(), orderID, item)
	if err != nil {
		return nil, err
	}
	return uc.repo.GetOrder(context.Background(), orderID)
}

func (uc *orderUseCase) RemoveOrderItem(orderID, itemID string) (*domain.Order, error) {
	err := uc.repo.RemoveOrderItem(context.Background(), orderID, itemID)
	if err != nil {
		return nil, err
	}
	return uc.repo.GetOrder(context.Background(), orderID)
}

func (uc *orderUseCase) CalculateOrderTotal(orderID string) (float64, error) {
	order, err := uc.repo.GetOrder(context.Background(), orderID)
	if err != nil {
		return 0, err
	}
	var total float64
	for _, item := range order.Items {
		total += item.Price * float64(item.Quantity)
	}
	return total, nil
}

func (uc *orderUseCase) AssignCourier(orderID, courierID string) (*domain.Order, error) {
	err := uc.repo.AssignCourier(context.Background(), orderID, courierID)
	if err != nil {
		return nil, err
	}
	return uc.repo.GetOrder(context.Background(), orderID)
}
