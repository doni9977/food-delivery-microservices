package grpc

import (
	"context"
	"restaurant-service/internal/domain"
	"restaurant-service/pb"
)

type RestaurantHandler struct {
	pb.UnimplementedRestaurantServiceServer
	uc domain.RestaurantUseCase
}

func NewRestaurantHandler(uc domain.RestaurantUseCase) *RestaurantHandler {
	return &RestaurantHandler{uc: uc}
}

func (h *RestaurantHandler) GetRestaurant(ctx context.Context, req *pb.GetRestaurantRequest) (*pb.RestaurantResponse, error) {
	res, err := h.uc.GetRestaurant(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.RestaurantResponse{
		Restaurant: &pb.Restaurant{
			Id:      res.ID,
			Name:    res.Name,
			Address: res.Address,
			Rating:  res.Rating,
		},
	}, nil
}

func (h *RestaurantHandler) CreateRestaurant(ctx context.Context, req *pb.CreateRestaurantRequest) (*pb.RestaurantResponse, error) {
	res, err := h.uc.CreateRestaurant(ctx, req.Name, req.Address)
	if err != nil {
		return nil, err
	}
	return &pb.RestaurantResponse{
		Restaurant: &pb.Restaurant{
			Id:      res.ID,
			Name:    res.Name,
			Address: res.Address,
		},
	}, nil
}

func (h *RestaurantHandler) UpdateRestaurant(ctx context.Context, req *pb.UpdateRestaurantRequest) (*pb.RestaurantResponse, error) {
	res, err := h.uc.UpdateRestaurant(ctx, req.Id, req.Name, req.Address)
	if err != nil {
		return nil, err
	}
	return &pb.RestaurantResponse{
		Restaurant: &pb.Restaurant{
			Id:      res.ID,
			Name:    res.Name,
			Address: res.Address,
		},
	}, nil
}

func (h *RestaurantHandler) DeleteRestaurant(ctx context.Context, req *pb.DeleteRestaurantRequest) (*pb.DeleteResponse, error) {
	err := h.uc.DeleteRestaurant(ctx, req.Id)
	return &pb.DeleteResponse{Success: err == nil}, err
}

func (h *RestaurantHandler) ListRestaurants(ctx context.Context, req *pb.ListRestaurantsRequest) (*pb.ListRestaurantsResponse, error) {
	list, err := h.uc.ListRestaurants(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, err
	}
	var res []*pb.Restaurant
	for _, item := range list {
		res = append(res, &pb.Restaurant{Id: item.ID, Name: item.Name, Address: item.Address, Rating: item.Rating})
	}
	return &pb.ListRestaurantsResponse{Restaurants: res}, nil
}

func (h *RestaurantHandler) SearchRestaurants(ctx context.Context, req *pb.SearchRequest) (*pb.ListRestaurantsResponse, error) {
	list, err := h.uc.SearchRestaurants(ctx, req.Query)
	if err != nil {
		return nil, err
	}
	var res []*pb.Restaurant
	for _, item := range list {
		res = append(res, &pb.Restaurant{Id: item.ID, Name: item.Name, Address: item.Address, Rating: item.Rating})
	}
	return &pb.ListRestaurantsResponse{Restaurants: res}, nil
}

func (h *RestaurantHandler) GetMenu(ctx context.Context, req *pb.GetMenuRequest) (*pb.MenuResponse, error) {
	list, err := h.uc.GetMenu(ctx, req.RestaurantId)
	if err != nil {
		return nil, err
	}
	var items []*pb.MenuItem
	for _, i := range list {
		items = append(items, &pb.MenuItem{
			Id:           i.ID,
			RestaurantId: i.RestaurantID,
			Name:         i.Name,
			Price:        i.Price,
		})
	}
	return &pb.MenuResponse{Items: items}, nil
}

func (h *RestaurantHandler) CreateMenuItem(ctx context.Context, req *pb.CreateMenuItemRequest) (*pb.MenuItem, error) {
	item, err := h.uc.CreateMenuItem(ctx, req.RestaurantId, req.Name, req.Price)
	if err != nil {
		return nil, err
	}
	return &pb.MenuItem{Id: item.ID, RestaurantId: item.RestaurantID, Name: item.Name, Price: item.Price}, nil
}

func (h *RestaurantHandler) UpdateMenuItem(ctx context.Context, req *pb.UpdateMenuItemRequest) (*pb.MenuItem, error) {
	item, err := h.uc.UpdateMenuItem(ctx, req.Id, req.Name, req.Price)
	if err != nil {
		return nil, err
	}
	return &pb.MenuItem{Id: item.ID, RestaurantId: item.RestaurantID, Name: item.Name, Price: item.Price}, nil
}

func (h *RestaurantHandler) DeleteMenuItem(ctx context.Context, req *pb.DeleteMenuItemRequest) (*pb.DeleteResponse, error) {
	err := h.uc.DeleteMenuItem(ctx, req.Id)
	return &pb.DeleteResponse{Success: err == nil}, err
}

func (h *RestaurantHandler) AddRestaurantReview(ctx context.Context, req *pb.AddReviewRequest) (*pb.ReviewResponse, error) {
	rv, err := h.uc.AddReview(ctx, req.RestaurantId, req.UserId, req.Rating, req.Comment)
	if err != nil {
		return nil, err
	}
	return &pb.ReviewResponse{
		Review: &pb.Review{
			Id:           rv.ID,
			RestaurantId: rv.RestaurantID,
			UserId:       rv.UserID,
			Rating:       rv.Rating,
			Comment:      rv.Comment,
		},
	}, nil
}

func (h *RestaurantHandler) ListRestaurantReviews(ctx context.Context, req *pb.ListReviewsRequest) (*pb.ListReviewsResponse, error) {
	list, err := h.uc.ListReviews(ctx, req.RestaurantId)
	if err != nil {
		return nil, err
	}
	var reviews []*pb.Review
	for _, i := range list {
		reviews = append(reviews, &pb.Review{
			Id:           i.ID,
			RestaurantId: i.RestaurantID,
			UserId:       i.UserID,
			Rating:       i.Rating,
			Comment:      i.Comment,
		})
	}
	return &pb.ListReviewsResponse{Reviews: reviews}, nil
}
