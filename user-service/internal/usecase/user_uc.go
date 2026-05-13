package usecase

import (
	"context"

	"github.com/danialmarat/final_ap/user-service/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase struct {
	repo domain.UserRepository
}

func NewUserUseCase(
	repo domain.UserRepository,
) *UserUseCase {

	return &UserUseCase{
		repo: repo,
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

	return user, nil
}
