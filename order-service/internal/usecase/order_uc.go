package usecase

import (
	"fmt"
	"github.com/nats-io/nats.go"
	"order-service/internal/domain"
)

type OrderUseCase struct {
	repo domain.OrderRepository
	nc   *nats.Conn
}

func NewOrderUseCase(repo domain.OrderRepository, nc *nats.Conn) *OrderUseCase {
	return &OrderUseCase{repo: repo, nc: nc}
}

func (uc *OrderUseCase) CreateOrder(userID, restaurantID string) (*domain.Order, error) {
	order := &domain.Order{
		UserID:       userID,
		RestaurantID: restaurantID,
		Status:       "PENDING",
		TotalAmount:  2500.0,
	}

	if err := uc.repo.Create(order); err != nil {
		return nil, err
	}

	if uc.nc != nil {
		msg := fmt.Sprintf("Order %s created for user %s", order.ID, order.UserID)
		_ = uc.nc.Publish("order.created", []byte(msg))
	}

	return order, nil
}
