package postgres

import (
	"context"
	"database/sql"

	"restaurant-service/internal/domain"
)

type restaurantRepo struct {
	db *sql.DB
}

func NewRestaurantRepository(db *sql.DB) domain.RestaurantRepository {
	return &restaurantRepo{db: db}
}

func (r *restaurantRepo) GetRestaurant(ctx context.Context, id int64) (*domain.Restaurant, error) {
	res := &domain.Restaurant{}
	err := r.db.QueryRowContext(ctx, "SELECT id, name, address FROM restaurants WHERE id = $1", id).Scan(&res.ID, &res.Name, &res.Address)
	return res, err
}

func (r *restaurantRepo) GetMenu(ctx context.Context, restaurantID int64) ([]*domain.MenuItem, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, restaurant_id, name, price FROM menu_items WHERE restaurant_id = $1", restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []*domain.MenuItem
	for rows.Next() {
		i := &domain.MenuItem{}
		if err := rows.Scan(&i.ID, &i.RestaurantID, &i.Name, &i.Price); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

func (r *restaurantRepo) CreateRestaurant(ctx context.Context, res *domain.Restaurant) error {
	return r.db.QueryRowContext(ctx, "INSERT INTO restaurants (name, address) VALUES ($1, $2) RETURNING id", res.Name, res.Address).Scan(&res.ID)
}

func (r *restaurantRepo) UpdateRestaurant(ctx context.Context, res *domain.Restaurant) error {
	_, err := r.db.ExecContext(ctx, "UPDATE restaurants SET name = $1, address = $2 WHERE id = $3", res.Name, res.Address, res.ID)
	return err
}

func (r *restaurantRepo) DeleteRestaurant(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM restaurants WHERE id = $1", id)
	return err
}

func (r *restaurantRepo) ListRestaurants(ctx context.Context, limit, offset int32) ([]*domain.Restaurant, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name, address FROM restaurants LIMIT $1 OFFSET $2", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []*domain.Restaurant
	for rows.Next() {
		i := &domain.Restaurant{}
		if err := rows.Scan(&i.ID, &i.Name, &i.Address); err != nil {
			return nil, err
		}
		res = append(res, i)
	}
	return res, nil
}

func (r *restaurantRepo) SearchRestaurants(ctx context.Context, query string) ([]*domain.Restaurant, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name, address FROM restaurants WHERE name ILIKE $1", "%"+query+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []*domain.Restaurant
	for rows.Next() {
		i := &domain.Restaurant{}
		if err := rows.Scan(&i.ID, &i.Name, &i.Address); err != nil {
			return nil, err
		}
		res = append(res, i)
	}
	return res, nil
}

func (r *restaurantRepo) CreateMenuItem(ctx context.Context, item *domain.MenuItem) error {
	return r.db.QueryRowContext(ctx, "INSERT INTO menu_items (restaurant_id, name, price) VALUES ($1, $2, $3) RETURNING id", item.RestaurantID, item.Name, item.Price).Scan(&item.ID)
}

func (r *restaurantRepo) UpdateMenuItem(ctx context.Context, item *domain.MenuItem) error {
	_, err := r.db.ExecContext(ctx, "UPDATE menu_items SET name = $1, price = $2 WHERE id = $3", item.Name, item.Price, item.ID)
	return err
}

func (r *restaurantRepo) DeleteMenuItem(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM menu_items WHERE id = $1", id)
	return err
}

func (r *restaurantRepo) AddReview(ctx context.Context, rv *domain.Review) error {
	return r.db.QueryRowContext(ctx, "INSERT INTO reviews (restaurant_id, user_id, rating, comment) VALUES ($1, $2, $3, $4) RETURNING id", rv.RestaurantID, rv.UserID, rv.Rating, rv.Comment).Scan(&rv.ID)
}

func (r *restaurantRepo) ListReviews(ctx context.Context, restaurantID int64) ([]*domain.Review, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, restaurant_id, user_id, rating, comment FROM reviews WHERE restaurant_id = $1", restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rvs []*domain.Review
	for rows.Next() {
		i := &domain.Review{}
		if err := rows.Scan(&i.ID, &i.RestaurantID, &i.UserID, &i.Rating, &i.Comment); err != nil {
			return nil, err
		}
		rvs = append(rvs, i)
	}
	return rvs, nil
}
