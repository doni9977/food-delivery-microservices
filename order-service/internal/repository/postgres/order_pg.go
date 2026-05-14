package postgres

import (
	"context"
	"database/sql"
	"order-service/internal/domain"
)

type orderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *orderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) CreateOrder(ctx context.Context, order *domain.Order) error {
	query := `INSERT INTO orders (id, user_id, restaurant_id, status) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, order.ID, order.UserID, order.RestaurantID, order.Status)
	return err
}

func (r *orderRepository) GetOrder(ctx context.Context, orderID string) (*domain.Order, error) {
	order := &domain.Order{ID: orderID}
	query := `SELECT user_id, restaurant_id, status, COALESCE(courier_id, '') FROM orders WHERE id = $1`
	err := r.db.QueryRowContext(ctx, query, orderID).Scan(&order.UserID, &order.RestaurantID, &order.Status, &order.CourierID)
	if err != nil {
		return nil, err
	}

	itemQuery := `SELECT item_id, name, quantity, price FROM order_items WHERE order_id = $1`
	rows, err := r.db.QueryContext(ctx, itemQuery, orderID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item domain.OrderItem
			if err := rows.Scan(&item.ItemID, &item.Name, &item.Quantity, &item.Price); err == nil {
				order.Items = append(order.Items, item)
				order.Total += item.Price * float64(item.Quantity)
			}
		}
	}
	return order, nil
}

func (r *orderRepository) ListUserOrders(ctx context.Context, userID string) ([]*domain.Order, error) {
	query := `SELECT id, restaurant_id, status, COALESCE(courier_id, '') FROM orders WHERE TRIM(user_id) = $1`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		order := &domain.Order{UserID: userID}
		if err := rows.Scan(&order.ID, &order.RestaurantID, &order.Status, &order.CourierID); err != nil {
			continue
		}

		itemQuery := `SELECT item_id, name, quantity, price FROM order_items WHERE order_id = $1`
		itemRows, err := r.db.QueryContext(ctx, itemQuery, order.ID)
		if err == nil {
			for itemRows.Next() {
				var item domain.OrderItem
				if err := itemRows.Scan(&item.ItemID, &item.Name, &item.Quantity, &item.Price); err == nil {
					order.Items = append(order.Items, item)
					order.Total += item.Price * float64(item.Quantity)
				}
			}
			itemRows.Close()
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *orderRepository) ListRestaurantOrders(ctx context.Context, restaurantID string) ([]*domain.Order, error) {
	query := `SELECT id, user_id, status, COALESCE(courier_id, '') FROM orders WHERE restaurant_id = $1`
	rows, err := r.db.QueryContext(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		order := &domain.Order{RestaurantID: restaurantID}
		if err := rows.Scan(&order.ID, &order.UserID, &order.Status, &order.CourierID); err != nil {
			continue
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *orderRepository) UpdateOrderStatus(ctx context.Context, orderID, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, status, orderID)
	return err
}

func (r *orderRepository) AddOrderItem(ctx context.Context, orderID string, item domain.OrderItem) error {
	query := `INSERT INTO order_items (order_id, item_id, name, quantity, price) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.ExecContext(ctx, query, orderID, item.ItemID, item.Name, item.Quantity, item.Price)
	return err
}

func (r *orderRepository) RemoveOrderItem(ctx context.Context, orderID, itemID string) error {
	query := `DELETE FROM order_items WHERE order_id = $1 AND item_id = $2`
	_, err := r.db.ExecContext(ctx, query, orderID, itemID)
	return err
}

func (r *orderRepository) AssignCourier(ctx context.Context, orderID, courierID string) error {
	query := `UPDATE orders SET courier_id = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, courierID, orderID)
	return err
}
