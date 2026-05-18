package postgres

import (
	"context"
	"database/sql"
	"errors"
	"payment-service/internal/domain"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) CreatePaymentIntent(ctx context.Context, intent *domain.PaymentIntent) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO payment_intents (id, order_id, user_id, amount, currency, status)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, intent.ID, intent.OrderID, intent.UserID, intent.Amount, intent.Currency, intent.Status)
	return err
}

func (r *PaymentRepository) GetPaymentIntent(ctx context.Context, intentID string) (*domain.PaymentIntent, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, order_id, user_id, amount, currency, status
		FROM payment_intents
		WHERE id = $1
	`, intentID)
	intent := &domain.PaymentIntent{}
	if err := row.Scan(&intent.ID, &intent.OrderID, &intent.UserID, &intent.Amount, &intent.Currency, &intent.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return intent, nil
}

func (r *PaymentRepository) UpdatePaymentIntentStatus(ctx context.Context, intentID, status string) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE payment_intents
		SET status = $2
		WHERE id = $1
	`, intentID, status)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *PaymentRepository) CreatePayment(ctx context.Context, payment *domain.Payment) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO payments (id, order_id, user_id, amount, currency, status)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, payment.ID, payment.OrderID, payment.UserID, payment.Amount, payment.Currency, payment.Status)
	return err
}

func (r *PaymentRepository) GetPaymentByID(ctx context.Context, paymentID string) (*domain.Payment, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, order_id, user_id, amount, currency, status
		FROM payments
		WHERE id = $1
	`, paymentID)
	payment := &domain.Payment{}
	if err := row.Scan(&payment.ID, &payment.OrderID, &payment.UserID, &payment.Amount, &payment.Currency, &payment.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return payment, nil
}

func (r *PaymentRepository) GetPaymentByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, order_id, user_id, amount, currency, status
		FROM payments
		WHERE order_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, orderID)
	payment := &domain.Payment{}
	if err := row.Scan(&payment.ID, &payment.OrderID, &payment.UserID, &payment.Amount, &payment.Currency, &payment.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return payment, nil
}

func (r *PaymentRepository) ListPaymentsByUser(ctx context.Context, userID string, limit, offset int32) ([]*domain.Payment, error) {
	if limit <= 0 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, order_id, user_id, amount, currency, status
		FROM payments
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*domain.Payment
	for rows.Next() {
		payment := &domain.Payment{}
		if err := rows.Scan(&payment.ID, &payment.OrderID, &payment.UserID, &payment.Amount, &payment.Currency, &payment.Status); err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *PaymentRepository) UpdatePaymentStatus(ctx context.Context, paymentID, status string) (*domain.Payment, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE payments
		SET status = $2
		WHERE id = $1
		RETURNING id, order_id, user_id, amount, currency, status
	`, paymentID, status)
	payment := &domain.Payment{}
	if err := row.Scan(&payment.ID, &payment.OrderID, &payment.UserID, &payment.Amount, &payment.Currency, &payment.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return payment, nil
}

func (r *PaymentRepository) AddPaymentMethod(ctx context.Context, method *domain.PaymentMethod) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO payment_methods (id, user_id, last4, exp_month, exp_year)
		VALUES ($1, $2, $3, $4, $5)
	`, method.ID, method.UserID, method.Last4, method.ExpMonth, method.ExpYear)
	return err
}

func (r *PaymentRepository) GetPaymentMethod(ctx context.Context, paymentMethodID string) (*domain.PaymentMethod, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, last4, exp_month, exp_year
		FROM payment_methods
		WHERE id = $1
	`, paymentMethodID)
	method := &domain.PaymentMethod{}
	if err := row.Scan(&method.ID, &method.UserID, &method.Last4, &method.ExpMonth, &method.ExpYear); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return method, nil
}

func (r *PaymentRepository) ListPaymentMethodsByUser(ctx context.Context, userID string) ([]*domain.PaymentMethod, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, last4, exp_month, exp_year
		FROM payment_methods
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var methods []*domain.PaymentMethod
	for rows.Next() {
		method := &domain.PaymentMethod{}
		if err := rows.Scan(&method.ID, &method.UserID, &method.Last4, &method.ExpMonth, &method.ExpYear); err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return methods, nil
}

func (r *PaymentRepository) DeletePaymentMethod(ctx context.Context, paymentMethodID string) (bool, error) {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM payment_methods
		WHERE id = $1
	`, paymentMethodID)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if rows == 0 {
		return false, domain.ErrNotFound
	}
	return true, nil
}

func (r *PaymentRepository) AddPaymentHistory(ctx context.Context, paymentID, status string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO payment_history (payment_id, status)
		VALUES ($1, $2)
	`, paymentID, status)
	return err
}
