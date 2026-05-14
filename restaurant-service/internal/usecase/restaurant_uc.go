package usecase

import (
	"context"

	"restaurant-service/internal/domain"
)

type restaurantUC struct {
	repo domain.RestaurantRepository
}

func NewRestaurantUseCase(repo domain.RestaurantRepository) domain.RestaurantUseCase {
	return &restaurantUC{repo: repo}
}

func (u *restaurantUC) GetRestaurant(ctx context.Context, id int64) (*domain.Restaurant, error) {
	return u.repo.GetRestaurant(ctx, id)
}

func (u *restaurantUC) GetMenu(ctx context.Context, restaurantID int64) ([]*domain.MenuItem, error) {
	return u.repo.GetMenu(ctx, restaurantID)
}

func (u *restaurantUC) CreateRestaurant(ctx context.Context, name, address string) (*domain.Restaurant, error) {
	res := &domain.Restaurant{Name: name, Address: address}
	if err := u.repo.CreateRestaurant(ctx, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (u *restaurantUC) UpdateRestaurant(ctx context.Context, id int64, name, address string) (*domain.Restaurant, error) {
	res := &domain.Restaurant{ID: id, Name: name, Address: address}
	if err := u.repo.UpdateRestaurant(ctx, res); err != nil {
		return nil, err
	}
	return res, nil
}

func (u *restaurantUC) DeleteRestaurant(ctx context.Context, id int64) error {
	return u.repo.DeleteRestaurant(ctx, id)
}

func (u *restaurantUC) ListRestaurants(ctx context.Context, limit, offset int32) ([]*domain.Restaurant, error) {
	return u.repo.ListRestaurants(ctx, limit, offset)
}

func (u *restaurantUC) SearchRestaurants(ctx context.Context, query string) ([]*domain.Restaurant, error) {
	return u.repo.SearchRestaurants(ctx, query)
}

func (u *restaurantUC) CreateMenuItem(ctx context.Context, resID int64, name string, price float64) (*domain.MenuItem, error) {
	item := &domain.MenuItem{RestaurantID: resID, Name: name, Price: price}
	if err := u.repo.CreateMenuItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (u *restaurantUC) UpdateMenuItem(ctx context.Context, id int64, name string, price float64) (*domain.MenuItem, error) {
	item := &domain.MenuItem{ID: id, Name: name, Price: price}
	if err := u.repo.UpdateMenuItem(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (u *restaurantUC) DeleteMenuItem(ctx context.Context, id int64) error {
	return u.repo.DeleteMenuItem(ctx, id)
}

func (u *restaurantUC) AddReview(ctx context.Context, resID, userID int64, rating int32, comment string) (*domain.Review, error) {
	rv := &domain.Review{RestaurantID: resID, UserID: userID, Rating: rating, Comment: comment}
	if err := u.repo.AddReview(ctx, rv); err != nil {
		return nil, err
	}
	return rv, nil
}

func (u *restaurantUC) ListReviews(ctx context.Context, restaurantID int64) ([]*domain.Review, error) {
	return u.repo.ListReviews(ctx, restaurantID)
}
