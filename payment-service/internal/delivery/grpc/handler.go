package grpc

import (
	"context"
	"payment-service/internal/domain"
	"payment-service/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
	useCase domain.PaymentUseCase
}

func NewPaymentHandler(uc domain.PaymentUseCase) *PaymentHandler {
	return &PaymentHandler{useCase: uc}
}

func (h *PaymentHandler) PayOrder(ctx context.Context, req *pb.PayRequest) (*pb.PayResponse, error) {
	statusValue, err := h.useCase.PayOrder(ctx, req.OrderId, req.CardNumber)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.PayResponse{Status: statusValue}, nil
}

func (h *PaymentHandler) GetPaymentStatus(ctx context.Context, req *pb.GetPaymentStatusRequest) (*pb.PayResponse, error) {
	statusValue, err := h.useCase.GetPaymentStatus(ctx, req.OrderId)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &pb.PayResponse{Status: statusValue}, nil
}

func (h *PaymentHandler) CreatePaymentIntent(ctx context.Context, req *pb.CreatePaymentIntentRequest) (*pb.PaymentIntentResponse, error) {
	intent, err := h.useCase.CreatePaymentIntent(ctx, req.OrderId, req.UserId, req.Amount, req.Currency)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &pb.PaymentIntentResponse{IntentId: intent.ID, Status: intent.Status}, nil
}

func (h *PaymentHandler) ConfirmPayment(ctx context.Context, req *pb.ConfirmPaymentRequest) (*pb.PaymentResponse, error) {
	payment, err := h.useCase.ConfirmPayment(ctx, req.IntentId, req.PaymentMethodId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return toPaymentResponse(payment), nil
}

func (h *PaymentHandler) CancelPayment(ctx context.Context, req *pb.CancelPaymentRequest) (*pb.PaymentResponse, error) {
	payment, err := h.useCase.CancelPayment(ctx, req.PaymentId)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return toPaymentResponse(payment), nil
}

func (h *PaymentHandler) RefundPayment(ctx context.Context, req *pb.RefundPaymentRequest) (*pb.PaymentResponse, error) {
	payment, err := h.useCase.RefundPayment(ctx, req.PaymentId, req.Amount)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return toPaymentResponse(payment), nil
}

func (h *PaymentHandler) GetPaymentHistory(ctx context.Context, req *pb.GetPaymentHistoryRequest) (*pb.PaymentHistoryResponse, error) {
	payments, err := h.useCase.GetPaymentHistory(ctx, req.UserId, req.Limit, req.Offset)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	result := make([]*pb.PaymentResponse, 0, len(payments))
	for _, payment := range payments {
		result = append(result, toPaymentResponse(payment))
	}

	return &pb.PaymentHistoryResponse{Payments: result}, nil
}

func (h *PaymentHandler) GetPaymentByOrder(ctx context.Context, req *pb.GetPaymentByOrderRequest) (*pb.PaymentResponse, error) {
	payment, err := h.useCase.GetPaymentByOrder(ctx, req.OrderId)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return toPaymentResponse(payment), nil
}

func (h *PaymentHandler) AddPaymentMethod(ctx context.Context, req *pb.AddPaymentMethodRequest) (*pb.PaymentMethodResponse, error) {
	method, err := h.useCase.AddPaymentMethod(ctx, req.UserId, req.CardNumber, req.ExpMonth, req.ExpYear, req.Cvc)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return toPaymentMethodResponse(method), nil
}

func (h *PaymentHandler) DeletePaymentMethod(ctx context.Context, req *pb.DeletePaymentMethodRequest) (*pb.DeletePaymentMethodResponse, error) {
	ok, err := h.useCase.DeletePaymentMethod(ctx, req.PaymentMethodId)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &pb.DeletePaymentMethodResponse{Success: ok}, nil
}

func (h *PaymentHandler) ListPaymentMethods(ctx context.Context, req *pb.ListPaymentMethodsRequest) (*pb.ListPaymentMethodsResponse, error) {
	methods, err := h.useCase.ListPaymentMethods(ctx, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	result := make([]*pb.PaymentMethodResponse, 0, len(methods))
	for _, method := range methods {
		result = append(result, toPaymentMethodResponse(method))
	}

	return &pb.ListPaymentMethodsResponse{Methods: result}, nil
}

func (h *PaymentHandler) CapturePayment(ctx context.Context, req *pb.CapturePaymentRequest) (*pb.PaymentResponse, error) {
	payment, err := h.useCase.CapturePayment(ctx, req.PaymentId)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return toPaymentResponse(payment), nil
}

func toPaymentResponse(payment *domain.Payment) *pb.PaymentResponse {
	return &pb.PaymentResponse{
		PaymentId: payment.ID,
		OrderId:   payment.OrderID,
		UserId:    payment.UserID,
		Amount:    payment.Amount,
		Currency:  payment.Currency,
		Status:    payment.Status,
	}
}

func toPaymentMethodResponse(method *domain.PaymentMethod) *pb.PaymentMethodResponse {
	return &pb.PaymentMethodResponse{
		PaymentMethodId: method.ID,
		Last4:           method.Last4,
		ExpMonth:        method.ExpMonth,
		ExpYear:         method.ExpYear,
	}
}
