package domain

import "context"

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Name         string
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type UserUseCase interface {
	Register(ctx context.Context, email, password, name string) (*User, error)
}
