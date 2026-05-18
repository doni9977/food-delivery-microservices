package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"api-gateway/routes"
	orderPb "order-service/pb"
	paymentPb "payment-service/pb"
	restaurantPb "restaurant-service/pb"

	userPb "github.com/danialmarat/final_ap/user-service/pb"
)

func protoToJSON(c *gin.Context, msg proto.Message) {
	m := protojson.MarshalOptions{
		EmitUnpopulated: true,
		UseProtoNames:   true,
	}
	jsonBytes, err := m.Marshal(msg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Data(http.StatusOK, "application/json", jsonBytes)
}

func main() {
	r := gin.Default()

	orderConn, err := grpc.NewClient("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer orderConn.Close()
	orderClient := orderPb.NewOrderServiceClient(orderConn)

	paymentConn, err := grpc.NewClient("localhost:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer paymentConn.Close()
	paymentClient := paymentPb.NewPaymentServiceClient(paymentConn)

	restaurantConn, err := grpc.NewClient("localhost:50054", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer restaurantConn.Close()
	restaurantClient := restaurantPb.NewRestaurantServiceClient(restaurantConn)

	userConn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer userConn.Close()
	userClient := userPb.NewUserServiceClient(userConn)

	routes.RegisterPaymentRoutes(r, paymentClient)
	routes.RegisterRestaurantRoutes(r, restaurantClient)
	routes.RegisterUserRoutes(r, userClient)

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
		protoToJSON(c, resp)
	})

	r.GET("/api/orders/:id", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.GetOrder(ctx, &orderPb.GetOrderRequest{OrderId: c.Param("id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.GET("/api/orders/user/:user_id", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.ListUserOrders(ctx, &orderPb.ListUserOrdersRequest{UserId: c.Param("user_id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.GET("/api/orders/restaurant/:restaurant_id", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.ListRestaurantOrders(ctx, &orderPb.ListRestaurantOrdersRequest{RestaurantId: c.Param("restaurant_id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.PATCH("/api/orders/:id/status", func(c *gin.Context) {
		var reqBody struct {
			Status string `json:"status"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.UpdateOrderStatus(ctx, &orderPb.UpdateOrderStatusRequest{
			OrderId: c.Param("id"),
			Status:  reqBody.Status,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/orders/:id/cancel", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.CancelOrder(ctx, &orderPb.CancelOrderRequest{OrderId: c.Param("id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/orders/:id/items", func(c *gin.Context) {
		var reqBody struct {
			ItemID   string  `json:"item_id"`
			Name     string  `json:"name"`
			Quantity int32   `json:"quantity"`
			Price    float64 `json:"price"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.AddOrderItem(ctx, &orderPb.AddOrderItemRequest{
			OrderId: c.Param("id"),
			Item: &orderPb.OrderItem{
				ItemId:   reqBody.ItemID,
				Name:     reqBody.Name,
				Quantity: reqBody.Quantity,
				Price:    reqBody.Price,
			},
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.DELETE("/api/orders/:id/items/:item_id", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.RemoveOrderItem(ctx, &orderPb.RemoveOrderItemRequest{
			OrderId: c.Param("id"),
			ItemId:  c.Param("item_id"),
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.GET("/api/orders/:id/total", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.CalculateOrderTotal(ctx, &orderPb.CalculateOrderTotalRequest{OrderId: c.Param("id")})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/orders/:id/courier", func(c *gin.Context) {
		var reqBody struct {
			CourierID string `json:"courier_id"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := orderClient.AssignCourier(ctx, &orderPb.AssignCourierRequest{
			OrderId:   c.Param("id"),
			CourierId: reqBody.CourierID,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.Run(":8080")
}
