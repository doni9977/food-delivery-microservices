package usecase

import (
	"context"
	"errors"

	emailPkg "github.com/danialmarat/final_ap/user-service/internal/email"

	"github.com/danialmarat/final_ap/user-service/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase struct {
	repo   domain.UserRepository
	sender emailPkg.Sender
}

func NewUserUseCase(
	repo domain.UserRepository,
	sender emailPkg.Sender,
) *UserUseCase {

	return &UserUseCase{
		repo:   repo,
		sender: sender,
	}
}

func (uc *UserUseCase) Register(
	ctx context.Context,
	email,
	password,
	name string,
) (*domain.User, error) {

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:        email,
		PasswordHash: string(hashedPassword),
		Name:         name,
	}

	err = uc.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	_ = uc.sender.Send(
		user.Email,
		"Welcome to Food Platform",
		"Your account has been successfully created!",
	)

	return user, nil
}

func (uc *UserUseCase) GetProfile(
	ctx context.Context,
	id int64,
) (*domain.User, error) {

	return uc.repo.GetByID(ctx, id)
}

func (uc *UserUseCase) Login(
	ctx context.Context,
	email,
	password string,
) (*domain.User, error) {

	user, err := uc.repo.GetByEmail(
		ctx,
		email,
	)

	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (uc *UserUseCase) UpdateProfile(
	ctx context.Context,
	id int64,
	email,
	name string,
) (*domain.User, error) {

	user := &domain.User{
		ID:    id,
		Email: email,
		Name:  name,
	}

	err := uc.repo.UpdateProfile(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUseCase) ChangePassword(
	ctx context.Context,
	userID int64,
	oldPassword string,
	newPassword string,
) error {

	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(oldPassword),
	)

	if err != nil {
		return errors.New("old password is incorrect")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	return uc.repo.ChangePassword(
		ctx,
		userID,
		string(hashedPassword),
	)
}

func (uc *UserUseCase) AddAddress(
	ctx context.Context,
	userID int64,
	address string,
) (*domain.Address, error) {

	addr := &domain.Address{
		UserID:    userID,
		Address:   address,
		IsDefault: false,
	}

	err := uc.repo.AddAddress(ctx, addr)
	if err != nil {
		return nil, err
	}

	return addr, nil
}

func (uc *UserUseCase) ListAddresses(
	ctx context.Context,
	userID int64,
) ([]*domain.Address, error) {

	return uc.repo.ListAddresses(
		ctx,
		userID,
	)
}

func (uc *UserUseCase) DeleteAddress(
	ctx context.Context,
	id int64,
) error {

	return uc.repo.DeleteAddress(
		ctx,
		id,
	)
}

func (uc *UserUseCase) UpdateAddress(
	ctx context.Context,
	id int64,
	address string,
) (*domain.Address, error) {

	err := uc.repo.UpdateAddress(
		ctx,
		id,
		address,
	)

	if err != nil {
		return nil, err
	}

	return &domain.Address{
		ID:      id,
		Address: address,
	}, nil
}

func (uc *UserUseCase) SetDefaultAddress(
	ctx context.Context,
	id int64,
	userID int64,
) error {

	return uc.repo.SetDefaultAddress(ctx, id, userID)
}