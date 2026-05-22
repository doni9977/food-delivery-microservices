package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"
	grpcDelivery "restaurant-service/internal/delivery/grpc"
	"restaurant-service/internal/repository/postgres"
	"restaurant-service/internal/usecase"
	pb "restaurant-service/pb"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://root:secretpassword@localhost:5437/delivery?sslmode=disable"
	}

	db, err := sql.Open("pgx", dsn)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	repo := postgres.NewRestaurantRepository(db)

	uc := usecase.NewRestaurantUseCase(repo)

	handler := grpcDelivery.NewRestaurantHandler(uc)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	reflection.Register(grpcServer)

	pb.RegisterRestaurantServiceServer(
		grpcServer,
		handler,
	)

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		if err := http.ListenAndServe(":2112", mux); err != nil {
			log.Printf("metrics server error: %v", err)
		}
	}()

	log.Println("Restaurant Service running on :50052")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
