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

func (r *UserRepository) GetByID(
	ctx context.Context,
	id int64,
) (*domain.User, error) {

	query := `
		SELECT id, email, password_hash, name
		FROM users
		WHERE id = $1
	`

	user := &domain.User{}

	err := r.db.QueryRowContext(
		ctx,
		query,
		id,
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

func (r *UserRepository) AddAddress(
	ctx context.Context,
	address *domain.Address,
) error {

	query := `
		INSERT INTO addresses(user_id, address, is_default)
		VALUES($1, $2, $3)
		RETURNING id
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		address.UserID,
		address.Address,
		address.IsDefault,
	).Scan(&address.ID)
}

func (r *UserRepository) ListAddresses(
	ctx context.Context,
	userID int64,
) ([]*domain.Address, error) {

	query := `
		SELECT id, user_id, address, is_default
		FROM addresses
		WHERE user_id = $1
	`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		userID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var addresses []*domain.Address

	for rows.Next() {

		address := &domain.Address{}

		err := rows.Scan(
			&address.ID,
			&address.UserID,
			&address.Address,
			&address.IsDefault,
		)

		if err != nil {
			return nil, err
		}

		addresses = append(addresses, address)
	}

	return addresses, nil
}

func (r *UserRepository) DeleteAddress(
	ctx context.Context,
	id int64,
) error {

	query := `
		DELETE FROM addresses
		WHERE id = $1
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		id,
	)

	return err
}

func (r *UserRepository) UpdateAddress(
	ctx context.Context,
	id int64,
	address string,
) error {

	query := `
		UPDATE addresses
		SET address = $1
		WHERE id = $2
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		address,
		id,
	)

	return err
}

func (r *UserRepository) SetDefaultAddress(
	ctx context.Context,
	id int64,
	userID int64,
) error {

	_, err := r.db.ExecContext(
		ctx,
		"UPDATE addresses SET is_default = false WHERE user_id = $1",
		userID,
	)

	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(
		ctx,
		"UPDATE addresses SET is_default = true WHERE id = $1",
		id,
	)

	return err
}

func (r *UserRepository) UpdateProfile(
	ctx context.Context,
	user *domain.User,
) error {

	query := `
		UPDATE users
		SET email = $1, name = $2
		WHERE id = $3
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		user.Email,
		user.Name,
		user.ID,
	)

	return err
}

func (r *UserRepository) ChangePassword(
	ctx context.Context,
	userID int64,
	passwordHash string,
) error {

	query := `
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		passwordHash,
		userID,
	)

	return err
}