package domain

type PaymentUseCase interface {
	ProcessPayment(orderID, cardNumber string) error
}
