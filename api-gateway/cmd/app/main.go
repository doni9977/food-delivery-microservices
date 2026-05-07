package main

import (
	"log"
	"net/http"
	"time"

	pb "food-delivery-backend/proto/user"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Не удалось подключиться к User Service: %v", err)
	}
	defer conn.Close()

	userClient := pb.NewUserServiceClient(conn)

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := router.Group("/api/v1")
	{
		api.POST("/users/register", func(c *gin.Context) {
			var reqBody struct {
				Name     string `json:"name"`
				Email    string `json:"email"`
				Password string `json:"password"`
				Role     string `json:"role"`
			}

			if err := c.ShouldBindJSON(&reqBody); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат данных"})
				return
			}

			grpcResp, err := userClient.RegisterUser(c.Request.Context(), &pb.RegisterRequest{
				Name:     reqBody.Name,
				Email:    reqBody.Email,
				Password: reqBody.Password,
				Role:     reqBody.Role,
			})

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"user_id": grpcResp.UserId,
				"message": grpcResp.Message,
			})
		})
	}

	log.Println("🌐 API Gateway запущен на порту 8080...")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Ошибка запуска API Gateway: %v", err)
	}
}
