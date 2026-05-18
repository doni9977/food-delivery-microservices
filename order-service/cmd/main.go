package main

import (
	"database/sql"
	"log"
	"net"

	grpc_delivery "order-service/internal/delivery/grpc"
	"order-service/internal/repository/postgres"
	"order-service/internal/usecase"
	"order-service/pb"

	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
)

func main() {
	db, err := sql.Open("pgx", "postgres://root:secretpassword@localhost:5437/delivery?sslmode=disable")
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer db.Close()

	repo := postgres.NewOrderRepository(db)
	uc := usecase.NewOrderUseCase(repo)
	handler := grpc_delivery.NewOrderHandler(uc)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, handler)

	log.Println("Order Service is running on port 50052...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
