package grpc

import (
	"context"

	"github.com/danialmarat/final_ap/user-service/internal/domain"
	pb "github.com/danialmarat/final_ap/user-service/pb"
)

type Handler struct {
	pb.UnimplementedUserServiceServer
	uc domain.UserUseCase
}

func NewHandler(
	uc domain.UserUseCase,
) *Handler {

	return &Handler{
		uc: uc,
	}
}

func (h *Handler) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.RegisterResponse, error) {

	user, err := h.uc.Register(
		ctx,
		req.Email,
		req.Password,
		req.Name,
	)

	if err != nil {
		return nil, err
	}

	return &pb.RegisterResponse{
		UserId: string(rune(user.ID)),
	}, nil
}
