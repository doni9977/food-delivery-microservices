package main

import (
	"log"
	"net"

	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"

	paymentDelivery "payment-service/internal/delivery/grpc"
	"payment-service/internal/usecase"
	"payment-service/pb"
)

func main() {
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer nc.Close()

	uc := usecase.NewPaymentUseCase(nc)
	handler := paymentDelivery.NewPaymentHandler(uc)

	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("%v", err)
	}

	s := grpc.NewServer()
	pb.RegisterPaymentServiceServer(s, handler)

	log.Println("Payment Service gRPC started on :50053")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("%v", err)
	}
}
