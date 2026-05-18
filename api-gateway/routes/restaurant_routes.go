package routes

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	restaurantPb "restaurant-service/pb"
)

func restaurantProtoToJSON(c *gin.Context, msg proto.Message) {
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

func RegisterRestaurantRoutes(r *gin.Engine, client restaurantPb.RestaurantServiceClient) {
	r.GET("/api/restaurants", func(c *gin.Context) {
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
		resp, err := client.ListRestaurants(ctx, &restaurantPb.ListRestaurantsRequest{Limit: limit, Offset: offset})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.GET("/api/restaurants/search", func(c *gin.Context) {
		query := c.Query("query")
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.SearchRestaurants(ctx, &restaurantPb.SearchRequest{Query: query})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.GET("/api/restaurants/:id", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.GetRestaurant(ctx, &restaurantPb.GetRestaurantRequest{Id: id})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.POST("/api/restaurants", func(c *gin.Context) {
		var reqBody struct {
			Name    string `json:"name"`
			Address string `json:"address"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.CreateRestaurant(ctx, &restaurantPb.CreateRestaurantRequest{
			Name:    reqBody.Name,
			Address: reqBody.Address,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.PUT("/api/restaurants/:id", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		var reqBody struct {
			Name    string `json:"name"`
			Address string `json:"address"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.UpdateRestaurant(ctx, &restaurantPb.UpdateRestaurantRequest{
			Id:      id,
			Name:    reqBody.Name,
			Address: reqBody.Address,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.DELETE("/api/restaurants/:id", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.DeleteRestaurant(ctx, &restaurantPb.DeleteRestaurantRequest{Id: id})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.GET("/api/restaurants/:id/menu", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.GetMenu(ctx, &restaurantPb.GetMenuRequest{RestaurantId: id})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.POST("/api/restaurants/:id/menu", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		var reqBody struct {
			Name  string  `json:"name"`
			Price float64 `json:"price"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.CreateMenuItem(ctx, &restaurantPb.CreateMenuItemRequest{
			RestaurantId: id,
			Name:         reqBody.Name,
			Price:        reqBody.Price,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.PUT("/api/restaurants/menu/:id", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		var reqBody struct {
			Name  string  `json:"name"`
			Price float64 `json:"price"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.UpdateMenuItem(ctx, &restaurantPb.UpdateMenuItemRequest{
			Id:    id,
			Name:  reqBody.Name,
			Price: reqBody.Price,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.DELETE("/api/restaurants/menu/:id", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.DeleteMenuItem(ctx, &restaurantPb.DeleteMenuItemRequest{Id: id})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.POST("/api/restaurants/:id/reviews", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		var reqBody struct {
			UserID  int64  `json:"user_id"`
			Rating  int32  `json:"rating"`
			Comment string `json:"comment"`
		}
		if err := c.ShouldBindJSON(&reqBody); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.AddRestaurantReview(ctx, &restaurantPb.AddReviewRequest{
			RestaurantId: id,
			UserId:       reqBody.UserID,
			Rating:       reqBody.Rating,
			Comment:      reqBody.Comment,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})

	r.GET("/api/restaurants/:id/reviews", func(c *gin.Context) {
		id, err := parseInt64Param(c, "id")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		resp, err := client.ListRestaurantReviews(ctx, &restaurantPb.ListReviewsRequest{RestaurantId: id})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		restaurantProtoToJSON(c, resp)
	})
}

func parseInt64Param(c *gin.Context, key string) (int64, error) {
	value := c.Param(key)
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": key + " must be a number"})
		return 0, err
	}
	return parsed, nil
}
