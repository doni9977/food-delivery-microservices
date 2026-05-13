package postgres

import (
	"context"
	"database/sql"

	"github.com/danialmarat/final_ap/user-service/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	user *domain.User,
) error {

	query := `
		INSERT INTO users(email, password_hash, name)
		VALUES($1, $2, $3)
		RETURNING id
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.Name,
	).Scan(&user.ID)
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {

	query := `
		SELECT id, email, password_hash, name
		FROM users
		WHERE email = $1
	`

	user := &domain.User{}

	err := r.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}
