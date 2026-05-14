package domain

import "context"

type Restaurant struct {
	ID      int64
	Name    string
	Address string
	Rating  float32
}

type MenuItem struct {
	ID           int64
	RestaurantID int64
	Name         string
	Price        float64
}

type Review struct {
	ID           int64
	RestaurantID int64
	UserID       int64
	Rating       int32
	Comment      string
}

type RestaurantRepository interface {
	GetRestaurant(ctx context.Context, id int64) (*Restaurant, error)
	GetMenu(ctx context.Context, restaurantID int64) ([]*MenuItem, error)
	CreateRestaurant(ctx context.Context, res *Restaurant) error
	UpdateRestaurant(ctx context.Context, res *Restaurant) error
	DeleteRestaurant(ctx context.Context, id int64) error
	ListRestaurants(ctx context.Context, limit, offset int32) ([]*Restaurant, error)
	SearchRestaurants(ctx context.Context, query string) ([]*Restaurant, error)
	CreateMenuItem(ctx context.Context, item *MenuItem) error
	UpdateMenuItem(ctx context.Context, item *MenuItem) error
	DeleteMenuItem(ctx context.Context, id int64) error
	AddReview(ctx context.Context, review *Review) error
	ListReviews(ctx context.Context, restaurantID int64) ([]*Review, error)
}

type RestaurantUseCase interface {
	GetRestaurant(ctx context.Context, id int64) (*Restaurant, error)
	GetMenu(ctx context.Context, restaurantID int64) ([]*MenuItem, error)
	CreateRestaurant(ctx context.Context, name, address string) (*Restaurant, error)
	UpdateRestaurant(ctx context.Context, id int64, name, address string) (*Restaurant, error)
	DeleteRestaurant(ctx context.Context, id int64) error
	ListRestaurants(ctx context.Context, limit, offset int32) ([]*Restaurant, error)
	SearchRestaurants(ctx context.Context, query string) ([]*Restaurant, error)
	CreateMenuItem(ctx context.Context, resID int64, name string, price float64) (*MenuItem, error)
	UpdateMenuItem(ctx context.Context, id int64, name string, price float64) (*MenuItem, error)
	DeleteMenuItem(ctx context.Context, id int64) error
	AddReview(ctx context.Context, resID, userID int64, rating int32, comment string) (*Review, error)
	ListReviews(ctx context.Context, restaurantID int64) ([]*Review, error)
}
