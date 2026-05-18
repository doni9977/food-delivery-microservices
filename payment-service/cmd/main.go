package main

import (
	"database/sql"
	"log"
	"net"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"

	paymentDelivery "payment-service/internal/delivery/grpc"
	"payment-service/internal/repository/postgres"
	"payment-service/internal/usecase"
	"payment-service/pb"
)

func main() {
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer nc.Close()

	db, err := sql.Open("postgres", "postgres://root:secretpassword@localhost:5437/delivery?sslmode=disable")
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("%v", err)
	}

	repo := postgres.NewPaymentRepository(db)
	uc := usecase.NewPaymentUseCase(repo, nc)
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
