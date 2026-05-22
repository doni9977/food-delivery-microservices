package routes

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	userPb "github.com/danialmarat/final_ap/user-service/pb"
)

func userProtoToJSON(c *gin.Context, msg proto.Message) {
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

func RegisterUserRoutes(r *gin.Engine, client userPb.UserServiceClient) {
	r.POST("/api/users/register", func(c *gin.Context) {
		var reqBody struct {
			Email    string `json:"email"`
			Password string `json:"password"`
			Name     string `json:"name"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.Register(ctx, &userPb.RegisterRequest{
			Email:    reqBody.Email,
			Password: reqBody.Password,
			Name:     reqBody.Name,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/register: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/login", func(c *gin.Context) {
		var reqBody struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.Login(ctx, &userPb.LoginRequest{
			Email:    reqBody.Email,
			Password: reqBody.Password,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/login: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.GET("/api/users/:id", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.GetProfile(ctx, &userPb.GetProfileRequest{UserId: c.Param("id")})
		if err != nil {
			log.Printf("GRPC Error in GET /api/users/:id: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.PUT("/api/users/:id", func(c *gin.Context) {
		var reqBody struct {
			Email string `json:"email"`
			Name  string `json:"name"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.UpdateProfile(ctx, &userPb.UpdateProfileRequest{
			UserId: c.Param("id"),
			Email:  reqBody.Email,
			Name:   reqBody.Name,
		})
		if err != nil {
			log.Printf("GRPC Error in PUT /api/users/:id: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/:id/password", func(c *gin.Context) {
		var reqBody struct {
			OldPassword string `json:"old_password"`
			NewPassword string `json:"new_password"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.ChangePassword(ctx, &userPb.ChangePasswordRequest{
			UserId:      c.Param("id"),
			OldPassword: reqBody.OldPassword,
			NewPassword: reqBody.NewPassword,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/:id/password: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/password/reset", func(c *gin.Context) {
		var reqBody struct {
			Email string `json:"email"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.ResetPassword(ctx, &userPb.ResetPasswordRequest{Email: reqBody.Email})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/password/reset: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/password/reset/confirm", func(c *gin.Context) {
		var reqBody struct {
			Email       string `json:"email"`
			NewPassword string `json:"new_password"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.ConfirmResetPassword(ctx, &userPb.ConfirmResetPasswordRequest{
			Email:       reqBody.Email,
			NewPassword: reqBody.NewPassword,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/password/reset/confirm: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/:id/verify-email", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.VerifyEmail(ctx, &userPb.VerifyEmailRequest{UserId: c.Param("id")})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/:id/verify-email: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/email/verify", func(c *gin.Context) {
		var reqBody struct {
			Email string `json:"email"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.SendEmailVerification(ctx, &userPb.SendEmailVerificationRequest{Email: reqBody.Email})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/email/verify: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/:id/addresses", func(c *gin.Context) {
		var reqBody struct {
			Address string `json:"address"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.AddAddress(ctx, &userPb.AddAddressRequest{
			UserId:  c.Param("id"),
			Address: reqBody.Address,
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/:id/addresses: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.GET("/api/users/:id/addresses", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.ListAddresses(ctx, &userPb.ListAddressesRequest{UserId: c.Param("id")})
		if err != nil {
			log.Printf("GRPC Error in GET /api/users/:id/addresses: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.DELETE("/api/users/addresses/:address_id", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.DeleteAddress(ctx, &userPb.DeleteAddressRequest{Id: c.Param("address_id")})
		if err != nil {
			log.Printf("GRPC Error in DELETE /api/users/addresses/:address_id: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.PUT("/api/users/addresses/:address_id", func(c *gin.Context) {
		var reqBody struct {
			Address string `json:"address"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.UpdateAddress(ctx, &userPb.UpdateAddressRequest{
			Id:      c.Param("address_id"),
			Address: reqBody.Address,
		})
		if err != nil {
			log.Printf("GRPC Error in PUT /api/users/addresses/:address_id: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})

	r.POST("/api/users/:id/addresses/:address_id/default", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.SetDefaultAddress(ctx, &userPb.SetDefaultAddressRequest{
			Id:     c.Param("address_id"),
			UserId: c.Param("id"),
		})
		if err != nil {
			log.Printf("GRPC Error in POST /api/users/:id/addresses/:address_id/default: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userProtoToJSON(c, resp)
	})
}