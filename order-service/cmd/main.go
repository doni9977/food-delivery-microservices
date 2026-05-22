package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"

	grpc_delivery "order-service/internal/delivery/grpc"
	"order-service/internal/repository/postgres"
	"order-service/internal/usecase"
	"order-service/pb"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://root:secretpassword@localhost:5437/delivery?sslmode=disable"
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer db.Close()

	repo := postgres.NewOrderRepository(db)
	uc := usecase.NewOrderUseCase(repo)
	handler := grpc_delivery.NewOrderHandler(uc)

	lis, err := net.Listen("tcp", ":50054")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, handler)

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		if err := http.ListenAndServe(":2112", mux); err != nil {
			log.Printf("metrics server error: %v", err)
		}
	}()

	log.Println("Order Service is running on port 50054...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
