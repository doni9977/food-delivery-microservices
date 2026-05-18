package usecase

import (
	"context"
	"errors"
	"fmt"
	"payment-service/internal/domain"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

type paymentUseCase struct {
	repo domain.PaymentRepository
	nc   *nats.Conn
	seq  uint64
}

func NewPaymentUseCase(repo domain.PaymentRepository, nc *nats.Conn) domain.PaymentUseCase {
	return &paymentUseCase{repo: repo, nc: nc}
}

func (uc *paymentUseCase) PayOrder(ctx context.Context, orderID, cardNumber string) (string, error) {
	payment, err := uc.repo.GetPaymentByOrderID(ctx, orderID)
	if err == nil {
		return payment.Status, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return "", err
	}

	newPayment := &domain.Payment{
		ID:       uc.nextID("pay"),
		OrderID:  orderID,
		Status:   "PAID",
		Currency: "",
	}
	if err := uc.repo.CreatePayment(ctx, newPayment); err != nil {
		return "", err
	}
	if err := uc.repo.AddPaymentHistory(ctx, newPayment.ID, newPayment.Status); err != nil {
		return "", err
	}
	uc.publish(orderID, newPayment.Status)
	return newPayment.Status, nil
}

func (uc *paymentUseCase) GetPaymentStatus(ctx context.Context, orderID string) (string, error) {
	payment, err := uc.repo.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		return "", err
	}
	return payment.Status, nil
}

func (uc *paymentUseCase) CreatePaymentIntent(ctx context.Context, orderID, userID string, amount float64, currency string) (*domain.PaymentIntent, error) {
	intent := &domain.PaymentIntent{
		ID:       uc.nextID("intent"),
		OrderID:  orderID,
		UserID:   userID,
		Amount:   amount,
		Currency: currency,
		Status:   "REQUIRES_CONFIRMATION",
	}
	if err := uc.repo.CreatePaymentIntent(ctx, intent); err != nil {
		return nil, err
	}
	return intent, nil
}

func (uc *paymentUseCase) ConfirmPayment(ctx context.Context, intentID, paymentMethodID string) (*domain.Payment, error) {
	intent, err := uc.repo.GetPaymentIntent(ctx, intentID)
	if err != nil {
		return nil, err
	}
	if paymentMethodID != "" {
		if _, err := uc.repo.GetPaymentMethod(ctx, paymentMethodID); err != nil {
			return nil, err
		}
	}

	payment := &domain.Payment{
		ID:       uc.nextID("pay"),
		OrderID:  intent.OrderID,
		UserID:   intent.UserID,
		Amount:   intent.Amount,
		Currency: intent.Currency,
		Status:   "PAID",
	}
	if err := uc.repo.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}
	if err := uc.repo.UpdatePaymentIntentStatus(ctx, intent.ID, "CONFIRMED"); err != nil {
		return nil, err
	}
	if err := uc.repo.AddPaymentHistory(ctx, payment.ID, payment.Status); err != nil {
		return nil, err
	}
	uc.publish(intent.OrderID, payment.Status)
	return payment, nil
}

func (uc *paymentUseCase) CancelPayment(ctx context.Context, paymentID string) (*domain.Payment, error) {
	payment, err := uc.repo.UpdatePaymentStatus(ctx, paymentID, "CANCELED")
	if err != nil {
		return nil, err
	}
	if err := uc.repo.AddPaymentHistory(ctx, payment.ID, payment.Status); err != nil {
		return nil, err
	}
	uc.publish(payment.OrderID, payment.Status)
	return payment, nil
}

func (uc *paymentUseCase) RefundPayment(ctx context.Context, paymentID string, amount float64) (*domain.Payment, error) {
	payment, err := uc.repo.UpdatePaymentStatus(ctx, paymentID, "REFUNDED")
	if err != nil {
		return nil, err
	}
	if err := uc.repo.AddPaymentHistory(ctx, payment.ID, payment.Status); err != nil {
		return nil, err
	}
	uc.publish(payment.OrderID, payment.Status)
	return payment, nil
}

func (uc *paymentUseCase) GetPaymentHistory(ctx context.Context, userID string, limit, offset int32) ([]*domain.Payment, error) {
	return uc.repo.ListPaymentsByUser(ctx, userID, limit, offset)
}

func (uc *paymentUseCase) GetPaymentByOrder(ctx context.Context, orderID string) (*domain.Payment, error) {
	return uc.repo.GetPaymentByOrderID(ctx, orderID)
}

func (uc *paymentUseCase) AddPaymentMethod(ctx context.Context, userID, cardNumber string, expMonth, expYear int32, cvc string) (*domain.PaymentMethod, error) {
	last4 := cardNumber
	if len(cardNumber) > 4 {
		last4 = cardNumber[len(cardNumber)-4:]
	}
	method := &domain.PaymentMethod{
		ID:       uc.nextID("pm"),
		UserID:   userID,
		Last4:    last4,
		ExpMonth: expMonth,
		ExpYear:  expYear,
	}
	if err := uc.repo.AddPaymentMethod(ctx, method); err != nil {
		return nil, err
	}
	return method, nil
}

func (uc *paymentUseCase) DeletePaymentMethod(ctx context.Context, paymentMethodID string) (bool, error) {
	return uc.repo.DeletePaymentMethod(ctx, paymentMethodID)
}

func (uc *paymentUseCase) ListPaymentMethods(ctx context.Context, userID string) ([]*domain.PaymentMethod, error) {
	return uc.repo.ListPaymentMethodsByUser(ctx, userID)
}

func (uc *paymentUseCase) CapturePayment(ctx context.Context, paymentID string) (*domain.Payment, error) {
	payment, err := uc.repo.UpdatePaymentStatus(ctx, paymentID, "CAPTURED")
	if err != nil {
		return nil, err
	}
	if err := uc.repo.AddPaymentHistory(ctx, payment.ID, payment.Status); err != nil {
		return nil, err
	}
	uc.publish(payment.OrderID, payment.Status)
	return payment, nil
}

func (uc *paymentUseCase) nextID(prefix string) string {
	seq := atomic.AddUint64(&uc.seq, 1)
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), seq)
}

func (uc *paymentUseCase) publish(orderID, status string) {
	if uc.nc == nil {
		return
	}
	msg := fmt.Sprintf("order_id:%s,status:%s", orderID, status)
	_ = uc.nc.Publish("payment.status", []byte(msg))
}
