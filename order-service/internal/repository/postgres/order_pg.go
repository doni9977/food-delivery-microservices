package postgres

import (
	"database/sql"
	"order-service/internal/domain"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *domain.Order) error {
	query := `INSERT INTO orders (user_id, restaurant_id, status, total_amount) 
              VALUES ($1, $2, $3, $4) RETURNING id, created_at`

	return r.db.QueryRow(
		query,
		order.UserID,
		order.RestaurantID,
		order.Status,
		order.TotalAmount,
	).Scan(&order.ID, &order.CreatedAt)
}
