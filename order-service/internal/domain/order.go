package domain

import "time"

type Order struct {
	ID           string
	UserID       string
	RestaurantID string
	Status       string
	TotalAmount  float64
	CreatedAt    time.Time
}

type OrderRepository interface {
	Create(order *Order) error
}

type OrderUseCase interface {
	CreateOrder(userID, restaurantID string) (*Order, error)
}
