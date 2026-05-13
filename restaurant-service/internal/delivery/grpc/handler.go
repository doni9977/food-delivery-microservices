package grpc

import (
	"context"

	"github.com/danialmarat/final_ap/restaurant-service/internal/domain"
	pb "github.com/danialmarat/final_ap/restaurant-service/pb"
)

type Handler struct {
	pb.UnimplementedRestaurantServiceServer
	uc domain.RestaurantUseCase
}

func NewHandler(
	uc domain.RestaurantUseCase,
) *Handler {

	return &Handler{
		uc: uc,
	}
}

func (h *Handler) GetRestaurant(
	ctx context.Context,
	req *pb.GetRestaurantRequest,
) (*pb.RestaurantResponse, error) {

	restaurant, err := h.uc.GetRestaurant(
		ctx,
		req.Id,
	)

	if err != nil {
		return nil, err
	}

	return &pb.RestaurantResponse{
		Id:          restaurant.ID,
		Name:        restaurant.Name,
		Description: restaurant.Description,
		Address:     restaurant.Address,
	}, nil
}

func (h *Handler) GetMenu(
	ctx context.Context,
	req *pb.GetMenuRequest,
) (*pb.MenuResponse, error) {

	items, err := h.uc.GetMenu(
		ctx,
		req.RestaurantId,
	)

	if err != nil {
		return nil, err
	}

	var pbItems []*pb.MenuItem

	for _, item := range items {

		pbItems = append(pbItems, &pb.MenuItem{
			Id:           item.ID,
			RestaurantId: item.RestaurantID,
			Name:         item.Name,
			Description:  item.Description,
			Price:        item.Price,
		})
	}

	return &pb.MenuResponse{
		Items: pbItems,
	}, nil
}
