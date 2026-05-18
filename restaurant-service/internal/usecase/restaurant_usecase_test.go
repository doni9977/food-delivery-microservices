package usecase_test

import (
	"context"
	"testing"

	"restaurant-service/internal/domain"
	"restaurant-service/internal/usecase"
)

type restaurantRepoMock struct {
	domain.RestaurantRepository
	createRestaurant func(ctx context.Context, res *domain.Restaurant) error
}

func (m *restaurantRepoMock) CreateRestaurant(ctx context.Context, res *domain.Restaurant) error {
	return m.createRestaurant(ctx, res)
}

func TestCreateRestaurant_Success(t *testing.T) {
	mock := &restaurantRepoMock{
		createRestaurant: func(ctx context.Context, res *domain.Restaurant) error {
			res.ID = 1
			return nil
		},
	}

	uc := usecase.NewRestaurantUseCase(mock)

	res, err := uc.CreateRestaurant(context.Background(), "Krusty Krab", "25 Conch Street")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if res.ID != 1 {
		t.Fatalf("expected assigned ID to be 1, got %d", res.ID)
	}
	if res.Name != "Krusty Krab" {
		t.Errorf("expected name to be 'Krusty Krab', got '%s'", res.Name)
	}
}
