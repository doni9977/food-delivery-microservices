package routes

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	paymentPb "payment-service/pb"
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

func RegisterPaymentRoutes(r *gin.Engine, client paymentPb.PaymentServiceClient) {
	r.POST("/api/payments/intents", func(c *gin.Context) {
		var reqBody struct {
			OrderID  string  `json:"order_id"`
			UserID   string  `json:"user_id"`
			Amount   float64 `json:"amount"`
			Currency string  `json:"currency"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.CreatePaymentIntent(ctx, &paymentPb.CreatePaymentIntentRequest{
			OrderId:  reqBody.OrderID,
			UserId:   reqBody.UserID,
			Amount:   reqBody.Amount,
			Currency: reqBody.Currency,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/payments/intents: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/payments/methods", func(c *gin.Context) {
		var reqBody struct {
			UserID     string `json:"user_id"`
			CardNumber string `json:"card_number"`
			ExpMonth   int32  `json:"exp_month"`
			ExpYear    int32  `json:"exp_year"`
			CVC        string `json:"cvc"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.AddPaymentMethod(ctx, &paymentPb.AddPaymentMethodRequest{
			UserId:     reqBody.UserID,
			CardNumber: reqBody.CardNumber,
			ExpMonth:   reqBody.ExpMonth,
			ExpYear:    reqBody.ExpYear,
			Cvc:        reqBody.CVC,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/payments/methods: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/payments/confirm", func(c *gin.Context) {
		var reqBody struct {
			IntentID        string `json:"intent_id"`
			PaymentMethodID string `json:"payment_method_id"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.ConfirmPayment(ctx, &paymentPb.ConfirmPaymentRequest{
			IntentId:        reqBody.IntentID,
			PaymentMethodId: reqBody.PaymentMethodID,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/payments/confirm: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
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
		resp, err := client.PayOrder(ctx, &paymentPb.PayRequest{
			OrderId:    reqBody.OrderID,
			CardNumber: reqBody.CardNumber,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/payments: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.GET("/api/payments/status", func(c *gin.Context) {
		orderID := c.Query("order_id")
		if orderID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "order_id is required"})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.GetPaymentStatus(ctx, &paymentPb.GetPaymentStatusRequest{OrderId: orderID})
		if err != nil {
			log.Printf("GRPC Error in GET /api/payments/status: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.GET("/api/payments/by-order", func(c *gin.Context) {
		orderID := c.Query("order_id")
		if orderID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "order_id is required"})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.GetPaymentByOrder(ctx, &paymentPb.GetPaymentByOrderRequest{OrderId: orderID})
		if err != nil {
			log.Printf("GRPC Error in GET /api/payments/by-order: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.GET("/api/payments/history", func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}
		limit, err := parseInt32Query(c, "limit")
		if err != nil {
			return
		}
		offset, err := parseInt32Query(c, "offset")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.GetPaymentHistory(ctx, &paymentPb.GetPaymentHistoryRequest{
			UserId: userID,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			log.Printf("GRPC Error in GET /api/payments/history: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.GET("/api/payments/methods", func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.ListPaymentMethods(ctx, &paymentPb.ListPaymentMethodsRequest{UserId: userID})
		if err != nil {
			log.Printf("GRPC Error in GET /api/payments/methods: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.DELETE("/api/payments/methods/:payment_method_id", func(c *gin.Context) {
		paymentMethodID := c.Param("payment_method_id")
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.DeletePaymentMethod(ctx, &paymentPb.DeletePaymentMethodRequest{PaymentMethodId: paymentMethodID})
		if err != nil {
			log.Printf("GRPC Error in DELETE /api/payments/methods/:payment_method_id: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/payments/:payment_id/cancel", func(c *gin.Context) {
		paymentID := c.Param("payment_id")
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.CancelPayment(ctx, &paymentPb.CancelPaymentRequest{PaymentId: paymentID})
		if err != nil {
			log.Printf("GRPC Error in POST /api/payments/:payment_id/cancel: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/payments/:payment_id/refund", func(c *gin.Context) {
		var reqBody struct {
			Amount float64 `json:"amount"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		paymentID := c.Param("payment_id")
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.RefundPayment(ctx, &paymentPb.RefundPaymentRequest{
			PaymentId: paymentID,
			Amount:    reqBody.Amount,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/payments/:payment_id/refund: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})

	r.POST("/api/payments/:payment_id/capture", func(c *gin.Context) {
		paymentID := c.Param("payment_id")
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.CapturePayment(ctx, &paymentPb.CapturePaymentRequest{PaymentId: paymentID})
		if err != nil {
			log.Printf("GRPC Error in POST /api/payments/:payment_id/capture: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		protoToJSON(c, resp)
	})
}

func parseInt32Query(c *gin.Context, key string) (int32, error) {
	value := c.Query(key)
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": key + " must be a number"})
		return 0, err
	}
	return int32(parsed), nil
}
