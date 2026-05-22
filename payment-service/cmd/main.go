package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"

	paymentDelivery "payment-service/internal/delivery/grpc"
	"payment-service/internal/repository/postgres"
	"payment-service/internal/usecase"
	"payment-service/pb"
)

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer nc.Close()

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://root:secretpassword@localhost:5437/delivery?sslmode=disable"
	}

	db, err := sql.Open("postgres", dsn)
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

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		if err := http.ListenAndServe(":2112", mux); err != nil {
			log.Printf("metrics server error: %v", err)
		}
	}()

	log.Println("Payment Service gRPC started on :50053")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("%v", err)
	}
}
