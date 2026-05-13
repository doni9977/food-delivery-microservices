package main

import (
	"database/sql"
	"log"
	"net"

	grpcDelivery "github.com/danialmarat/final_ap/restaurant-service/internal/delivery/grpc"
	"github.com/danialmarat/final_ap/restaurant-service/internal/repository/postgres"
	"github.com/danialmarat/final_ap/restaurant-service/internal/usecase"
	pb "github.com/danialmarat/final_ap/restaurant-service/pb"

	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
)

func main() {

	db, err := sql.Open(
		"pgx",
		"postgres://root:secretpassword@localhost:5437/delivery",
	)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	repo := postgres.NewRestaurantRepository(db)

	uc := usecase.NewRestaurantUseCase(repo)

	handler := grpcDelivery.NewHandler(uc)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterRestaurantServiceServer(
		grpcServer,
		handler,
	)

	log.Println("Restaurant Service running on :50052")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
