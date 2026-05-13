package usecase

import (
	"fmt"
	"payment-service/internal/domain"

	"github.com/nats-io/nats.go"
)

type paymentUseCase struct {
	nc *nats.Conn
}

func NewPaymentUseCase(nc *nats.Conn) domain.PaymentUseCase {
	return &paymentUseCase{nc: nc}
}

func (uc *paymentUseCase) ProcessPayment(orderID, cardNumber string) error {
	msg := fmt.Sprintf("order_id:%s,status:PAID", orderID)
	return uc.nc.Publish("payment.success", []byte(msg))
}
