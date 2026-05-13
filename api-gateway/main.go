package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	orderPb "order-service/pb"
	paymentPb "payment-service/pb"
)

func main() {
	r := gin.Default()

	orderConn, err := grpc.NewClient("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Ошибка подключения к Order Service: %v", err)
	}
	defer orderConn.Close()
	orderClient := orderPb.NewOrderServiceClient(orderConn)

	paymentConn, err := grpc.NewClient("localhost:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Ошибка подключения к Payment Service: %v", err)
	}
	defer paymentConn.Close()
	paymentClient := paymentPb.NewPaymentServiceClient(paymentConn)

	r.POST("/api/orders", func(c *gin.Context) {
		var reqBody struct {
			UserID       string `json:"user_id"`
			RestaurantID string `json:"restaurant_id"`
		}

		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		resp, err := orderClient.CreateOrder(ctx, &orderPb.CreateOrderRequest{
			UserId:       reqBody.UserID,
			RestaurantId: reqBody.RestaurantID,
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"order_id": resp.OrderId,
			"status":   resp.Status,
		})
	})

	r.POST("/api/payments", func(c *gin.Context) {
		var reqBody struct {
			OrderID    string `json:"order_id"`
			CardNumber string `json:"card_number"`
		}

		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		resp, err := paymentClient.PayOrder(ctx, &paymentPb.PayRequest{
			OrderId:    reqBody.OrderID,
			CardNumber: reqBody.CardNumber,
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": resp.Status,
		})
	})

	log.Println("API Gateway запущен на порту 8080")
	r.Run(":8080")
}
