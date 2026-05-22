package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	grpcDelivery "github.com/danialmarat/final_ap/user-service/internal/delivery/grpc"
	emailPkg "github.com/danialmarat/final_ap/user-service/internal/email"
	"github.com/danialmarat/final_ap/user-service/internal/repository/postgres"
	"github.com/danialmarat/final_ap/user-service/internal/usecase"
	pb "github.com/danialmarat/final_ap/user-service/pb"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
)

func main() {

	godotenv.Load()

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://root:secretpassword@localhost:5437/delivery?sslmode=disable"
	}

	db, err := sql.Open("pgx", dsn)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	userRepo := postgres.NewUserRepository(db)

	smtpPort, _ := strconv.Atoi(
		os.Getenv("SMTP_PORT"),
	)

	emailSender := emailPkg.NewSMTPSender(
		emailPkg.SMTPConfig{
			Host: os.Getenv("SMTP_HOST"),
			Port: smtpPort,
			User: os.Getenv("SMTP_USER"),
			Pass: os.Getenv("SMTP_PASS"),
			From: os.Getenv("SMTP_FROM"),
		},
	)

	userUC := usecase.NewUserUseCase(
		userRepo,
		emailSender,
	)

	handler := grpcDelivery.NewHandler(userUC)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterUserServiceServer(grpcServer, handler)

	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		if err := http.ListenAndServe(":2112", mux); err != nil {
			log.Printf("metrics server error: %v", err)
		}
	}()

	log.Println("gRPC server started on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
