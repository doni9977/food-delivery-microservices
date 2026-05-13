package usecase

import (
	"context"

	"github.com/danialmarat/final_ap/restaurant-service/internal/domain"
)

type RestaurantUseCase struct {
	repo domain.RestaurantRepository
}

func NewRestaurantUseCase(
	repo domain.RestaurantRepository,
) *RestaurantUseCase {

	return &RestaurantUseCase{
		repo: repo,
	}
}

func (uc *RestaurantUseCase) GetRestaurant(
	ctx context.Context,
	id int64,
) (*domain.Restaurant, error) {

	return uc.repo.GetRestaurant(ctx, id)
}

func (uc *RestaurantUseCase) GetMenu(
	ctx context.Context,
	restaurantID int64,
) ([]*domain.MenuItem, error) {

	return uc.repo.GetMenu(ctx, restaurantID)
}
