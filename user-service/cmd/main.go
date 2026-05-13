package main

import (
	"database/sql"
	"log"
	"net"

	grpcDelivery "github.com/danialmarat/final_ap/user-service/internal/delivery/grpc"
	"github.com/danialmarat/final_ap/user-service/internal/repository/postgres"
	"github.com/danialmarat/final_ap/user-service/internal/usecase"
	pb "github.com/danialmarat/final_ap/user-service/pb"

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

	userRepo := postgres.NewUserRepository(db)

	userUC := usecase.NewUserUseCase(userRepo)

	handler := grpcDelivery.NewHandler(userUC)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterUserServiceServer(grpcServer, handler)

	log.Println("gRPC server started on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
