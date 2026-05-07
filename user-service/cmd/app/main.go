package main

import (
	"context"
	"database/sql"
	"log"
	"net"

	pb "food-delivery-backend/proto/user"
	"food-delivery-backend/user-service/internal/repository"
	"food-delivery-backend/user-service/internal/usecase"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	pb.UnimplementedUserServiceServer
	useCase *usecase.UserUseCase
}

func (s *server) RegisterUser(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	log.Printf("Пришел реальный запрос на регистрацию: %s", req.Email)

	user, err := s.useCase.Register(req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		log.Printf("Ошибка регистрации: %v", err)
		return nil, err
	}

	return &pb.RegisterResponse{
		UserId:  user.ID,
		Message: "Пользователь успешно зарегистрирован в базе данных!",
	}, nil
}

func main() {
	connStr := "host=localhost port=5435 user=root password=secretpassword dbname=food_delivery sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("База данных недоступна: %v", err)
	}
	log.Println(" Успешное подключение к PostgreSQL")

	repo := repository.NewUserRepository(db)
	uc := usecase.NewUserUseCase(repo)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Ошибка при прослушивании порта: %v", err)
	}

	s := grpc.NewServer()

	pb.RegisterUserServiceServer(s, &server{useCase: uc})
	reflection.Register(s)

	log.Printf("User Service с реальной БД запущен")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}
