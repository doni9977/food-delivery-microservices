package postgres

import (
	"context"
	"database/sql"

	"github.com/danialmarat/final_ap/restaurant-service/internal/domain"
)

type RestaurantRepository struct {
	db *sql.DB
}

func NewRestaurantRepository(
	db *sql.DB,
) *RestaurantRepository {

	return &RestaurantRepository{
		db: db,
	}
}

func (r *RestaurantRepository) GetRestaurant(
	ctx context.Context,
	id int64,
) (*domain.Restaurant, error) {

	query := `
		SELECT id, name, description, address
		FROM restaurants
		WHERE id = $1
	`

	restaurant := &domain.Restaurant{}

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&restaurant.ID,
		&restaurant.Name,
		&restaurant.Description,
		&restaurant.Address,
	)

	if err != nil {
		return nil, err
	}

	return restaurant, nil
}

func (r *RestaurantRepository) GetMenu(
	ctx context.Context,
	restaurantID int64,
) ([]*domain.MenuItem, error) {

	query := `
		SELECT id, restaurant_id, name, description, price
		FROM menu_items
		WHERE restaurant_id = $1
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		restaurantID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var items []*domain.MenuItem

	for rows.Next() {

		item := &domain.MenuItem{}

		err := rows.Scan(
			&item.ID,
			&item.RestaurantID,
			&item.Name,
			&item.Description,
			&item.Price,
		)

		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return items, nil
}
