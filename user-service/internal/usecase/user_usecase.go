package usecase

import (
	"fmt"
	"food-delivery-backend/user-service/internal/domain"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase struct {
	repo domain.UserRepository
}

func NewUserUseCase(repo domain.UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

func (uc *UserUseCase) Register(name, email, password, role string) (*domain.User, error) {
	// 1. Шифруем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("ошибка хэширования пароля: %w", err)
	}

	// 2. Создаем сущность
	user := &domain.User{
		ID:           uuid.New().String(),
		Name:         name,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Role:         role,
	}

	// 3. Сохраняем в БД
	if err := uc.repo.Create(user); err != nil {
		return nil, fmt.Errorf("ошибка сохранения пользователя: %w", err)
	}

	return user, nil
}
