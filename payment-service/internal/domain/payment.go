package domain

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("not found")

type Payment struct {
	ID       string
	OrderID  string
	UserID   string
	Amount   float64
	Currency string
	Status   string
}

type PaymentIntent struct {
	ID       string
	OrderID  string
	UserID   string
	Amount   float64
	Currency string
	Status   string
}

type PaymentMethod struct {
	ID       string
	UserID   string
	Last4    string
	ExpMonth int32
	ExpYear  int32
}

type PaymentUseCase interface {
	PayOrder(ctx context.Context, orderID, cardNumber string) (string, error)
	GetPaymentStatus(ctx context.Context, orderID string) (string, error)
	CreatePaymentIntent(ctx context.Context, orderID, userID string, amount float64, currency string) (*PaymentIntent, error)
	ConfirmPayment(ctx context.Context, intentID, paymentMethodID string) (*Payment, error)
	CancelPayment(ctx context.Context, paymentID string) (*Payment, error)
	RefundPayment(ctx context.Context, paymentID string, amount float64) (*Payment, error)
	GetPaymentHistory(ctx context.Context, userID string, limit, offset int32) ([]*Payment, error)
	GetPaymentByOrder(ctx context.Context, orderID string) (*Payment, error)
	AddPaymentMethod(ctx context.Context, userID, cardNumber string, expMonth, expYear int32, cvc string) (*PaymentMethod, error)
	DeletePaymentMethod(ctx context.Context, paymentMethodID string) (bool, error)
	ListPaymentMethods(ctx context.Context, userID string) ([]*PaymentMethod, error)
	CapturePayment(ctx context.Context, paymentID string) (*Payment, error)
}

type PaymentRepository interface {
	CreatePaymentIntent(ctx context.Context, intent *PaymentIntent) error
	GetPaymentIntent(ctx context.Context, intentID string) (*PaymentIntent, error)
	UpdatePaymentIntentStatus(ctx context.Context, intentID, status string) error

	CreatePayment(ctx context.Context, payment *Payment) error
	GetPaymentByID(ctx context.Context, paymentID string) (*Payment, error)
	GetPaymentByOrderID(ctx context.Context, orderID string) (*Payment, error)
	ListPaymentsByUser(ctx context.Context, userID string, limit, offset int32) ([]*Payment, error)
	UpdatePaymentStatus(ctx context.Context, paymentID, status string) (*Payment, error)

	AddPaymentMethod(ctx context.Context, method *PaymentMethod) error
	GetPaymentMethod(ctx context.Context, paymentMethodID string) (*PaymentMethod, error)
	ListPaymentMethodsByUser(ctx context.Context, userID string) ([]*PaymentMethod, error)
	DeletePaymentMethod(ctx context.Context, paymentMethodID string) (bool, error)

	AddPaymentHistory(ctx context.Context, paymentID, status string) error
}
