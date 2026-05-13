package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"

	delivery "order-service/internal/delivery/grpc"
	"order-service/internal/repository/postgres"
	"order-service/internal/usecase"
	"order-service/pb"
)

func main() {
	connStr := "host=localhost port=5437 user=root password=secretpassword dbname=delivery sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		log.Printf("NATS not found: %v (продолжаем без него)", err)
	} else {
		defer nc.Close()
		fmt.Println("Connected to NATS")
	}

	repo := postgres.NewOrderRepository(db)
	uc := usecase.NewOrderUseCase(repo, nc)
	handler := delivery.NewOrderHandler(uc)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterOrderServiceServer(s, handler)

	fmt.Println("Order Service is running on port :50052")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
