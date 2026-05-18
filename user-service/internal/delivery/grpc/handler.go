package grpc

import (
	"context"

	"github.com/danialmarat/final_ap/user-service/internal/domain"
	pb "github.com/danialmarat/final_ap/user-service/pb"

	"strconv"
	"fmt"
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
		UserId: strconv.FormatInt(user.ID, 10),
	}, nil
}

func (h *Handler) GetProfile(
	ctx context.Context,
	req *pb.GetProfileRequest,
) (*pb.UserResponse, error) {

	id, err := strconv.ParseInt(
		req.UserId,
		10,
		64,
	)

	if err != nil {
		return nil, err
	}

	user, err := h.uc.GetProfile(
		ctx,
		id,
	)

	if err != nil {
		return nil, err
	}

	return &pb.UserResponse{
		Id:    strconv.FormatInt(user.ID, 10),
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

func (h *Handler) UpdateProfile(
	ctx context.Context,
	req *pb.UpdateProfileRequest,
) (*pb.UserResponse, error) {

	id, err := strconv.ParseInt(req.UserId, 10, 64)
	if err != nil {
		return nil, err
	}

	user, err := h.uc.UpdateProfile(
		ctx,
		id,
		req.Email,
		req.Name,
	)

	if err != nil {
		return nil, err
	}

	return &pb.UserResponse{
		Id:    strconv.FormatInt(user.ID, 10),
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

func (h *Handler) Login(
	ctx context.Context,
	req *pb.LoginRequest,
) (*pb.LoginResponse, error) {

	user, err := h.uc.Login(
		ctx,
		req.Email,
		req.Password,
	)

	if err != nil {
		return nil, err
	}

	return &pb.LoginResponse{
		AccessToken: fmt.Sprintf(
			"token-%d",
			user.ID,
		),
	}, nil
}

func (h *Handler) AddAddress(
	ctx context.Context,
	req *pb.AddAddressRequest,
) (*pb.AddressResponse, error) {

	userID, err := strconv.ParseInt(
		req.UserId,
		10,
		64,
	)

	if err != nil {
		return nil, err
	}

	address, err := h.uc.AddAddress(
		ctx,
		userID,
		req.Address,
	)

	if err != nil {
		return nil, err
	}

	return &pb.AddressResponse{
		Id:        strconv.FormatInt(address.ID, 10),
		UserId:    strconv.FormatInt(address.UserID, 10),
		Address:   address.Address,
		IsDefault: address.IsDefault,
	}, nil
}

func (h *Handler) ListAddresses(
	ctx context.Context,
	req *pb.ListAddressesRequest,
) (*pb.ListAddressesResponse, error) {

	userID, err := strconv.ParseInt(
		req.UserId,
		10,
		64,
	)

	if err != nil {
		return nil, err
	}

	addresses, err := h.uc.ListAddresses(
		ctx,
		userID,
	)

	if err != nil {
		return nil, err
	}

	var pbAddresses []*pb.AddressResponse

	for _, address := range addresses {

		pbAddresses = append(
			pbAddresses,
			&pb.AddressResponse{
				Id: strconv.FormatInt(
					address.ID,
					10,
				),
				UserId: strconv.FormatInt(
					address.UserID,
					10,
				),
				Address:   address.Address,
				IsDefault: address.IsDefault,
			},
		)
	}

	return &pb.ListAddressesResponse{
		Addresses: pbAddresses,
	}, nil
}

func (h *Handler) DeleteAddress(
	ctx context.Context,
	req *pb.DeleteAddressRequest,
) (*pb.DeleteAddressResponse, error) {

	id, err := strconv.ParseInt(
		req.Id,
		10,
		64,
	)

	if err != nil {
		return nil, err
	}

	err = h.uc.DeleteAddress(
		ctx,
		id,
	)

	if err != nil {
		return nil, err
	}

	return &pb.DeleteAddressResponse{
		Success: true,
	}, nil
}

func (h *Handler) UpdateAddress(
	ctx context.Context,
	req *pb.UpdateAddressRequest,
) (*pb.AddressResponse, error) {

	id, err := strconv.ParseInt(
		req.Id,
		10,
		64,
	)

	if err != nil {
		return nil, err
	}

	address, err := h.uc.UpdateAddress(
		ctx,
		id,
		req.Address,
	)

	if err != nil {
		return nil, err
	}

	return &pb.AddressResponse{
		Id:      strconv.FormatInt(address.ID, 10),
		Address: address.Address,
	}, nil
}

func (h *Handler) SetDefaultAddress(
	ctx context.Context,
	req *pb.SetDefaultAddressRequest,
) (*pb.AddressResponse, error) {

	id, err := strconv.ParseInt(req.Id, 10, 64)
	if err != nil {
		return nil, err
	}

	userID, err := strconv.ParseInt(req.UserId, 10, 64)
	if err != nil {
		return nil, err
	}

	err = h.uc.SetDefaultAddress(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return &pb.AddressResponse{
		Id:        req.Id,
		UserId:    req.UserId,
		IsDefault: true,
	}, nil
}

func (h *Handler) ChangePassword(
	ctx context.Context,
	req *pb.ChangePasswordRequest,
) (*pb.ChangePasswordResponse, error) {

	userID, err := strconv.ParseInt(
		req.UserId,
		10,
		64,
	)

	if err != nil {
		return nil, err
	}

	err = h.uc.ChangePassword(
		ctx,
		userID,
		req.OldPassword,
		req.NewPassword,
	)

	if err != nil {
		return nil, err
	}

	return &pb.ChangePasswordResponse{
		Success: true,
	}, nil
}

func (h *Handler) VerifyEmail(
	ctx context.Context,
	req *pb.VerifyEmailRequest,
) (*pb.VerifyEmailResponse, error) {

	return &pb.VerifyEmailResponse{
		Success: true,
	}, nil
}

func (h *Handler) SendEmailVerification(
	ctx context.Context,
	req *pb.SendEmailVerificationRequest,
) (*pb.SendEmailVerificationResponse, error) {

	return &pb.SendEmailVerificationResponse{
		Success: true,
	}, nil
}

func (h *Handler) ResetPassword(
	ctx context.Context,
	req *pb.ResetPasswordRequest,
) (*pb.ResetPasswordResponse, error) {

	return &pb.ResetPasswordResponse{
		Success: true,
	}, nil
}

func (h *Handler) ConfirmResetPassword(
	ctx context.Context,
	req *pb.ConfirmResetPasswordRequest,
) (*pb.ConfirmResetPasswordResponse, error) {

	return &pb.ConfirmResetPasswordResponse{
		Success: true,
	}, nil
}