package grpc

import (
	"context"
	"payment-service/internal/domain"
	"payment-service/pb"
)

type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
	useCase domain.PaymentUseCase
}

func NewPaymentHandler(uc domain.PaymentUseCase) *PaymentHandler {
	return &PaymentHandler{useCase: uc}
}

func (h *PaymentHandler) PayOrder(ctx context.Context, req *pb.PayRequest) (*pb.PayResponse, error) {
	err := h.useCase.ProcessPayment(req.OrderId, req.CardNumber)
	if err != nil {
		return nil, err
	}

	return &pb.PayResponse{Status: "SUCCESS"}, nil
}
