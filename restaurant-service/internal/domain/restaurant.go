package domain

import "context"

type Restaurant struct {
	ID          int64
	Name        string
	Description string
	Address     string
}

type MenuItem struct {
	ID           int64
	RestaurantID int64
	Name         string
	Description  string
	Price        float64
}

type RestaurantRepository interface {
	GetRestaurant(
		ctx context.Context,
		id int64,
	) (*Restaurant, error)

	GetMenu(
		ctx context.Context,
		restaurantID int64,
	) ([]*MenuItem, error)
}

type RestaurantUseCase interface {
	GetRestaurant(
		ctx context.Context,
		id int64,
	) (*Restaurant, error)

	GetMenu(
		ctx context.Context,
		restaurantID int64,
	) ([]*MenuItem, error)
}
