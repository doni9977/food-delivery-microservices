package domain

import "context"

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	Name         string
}

type Address struct {
	ID        int64
	UserID    int64
	Address   string
	IsDefault bool
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)

	ChangePassword(ctx context.Context, userID int64, passwordHash string, ) error
	AddAddress(ctx context.Context, address *Address) error
	ListAddresses(ctx context.Context, userID int64) ([]*Address, error)
	DeleteAddress(ctx context.Context, id int64) error
	UpdateAddress(ctx context.Context, id int64, address string) error
	SetDefaultAddress(ctx context.Context, id int64, userID int64) error

	UpdateProfile(ctx context.Context, user *User) error
}

type UserUseCase interface {
	Register(ctx context.Context, email, password, name string) (*User, error)
	Login(ctx context.Context, email, password string) (*User, error)
	ChangePassword(ctx context.Context, userID int64, oldPassword string, newPassword string, ) error
	GetProfile(ctx context.Context, id int64) (*User, error)
	UpdateProfile(ctx context.Context, id int64, email, name string) (*User, error)

	AddAddress(ctx context.Context, userID int64, address string) (*Address, error)
	ListAddresses(ctx context.Context, userID int64) ([]*Address, error)
	DeleteAddress(ctx context.Context, id int64) error
	UpdateAddress(ctx context.Context, id int64, address string) (*Address, error)
	SetDefaultAddress(ctx context.Context, id int64, userID int64) error
}