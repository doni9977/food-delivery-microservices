package repository

import (
	"database/sql"
	"fmt"
	"food-delivery-backend/user-service/internal/domain"

	_ "github.com/lib/pq"
)

type userRepo struct {
	db *sql.DB
}

// NewUserRepository создает новый репозиторий и заодно создает таблицу, если её нет
func NewUserRepository(db *sql.DB) domain.UserRepository {
	// Создаем таблицу для MVP напрямую при запуске
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		role VARCHAR(20) NOT NULL
	);`

	_, err := db.Exec(createTableQuery)
	if err != nil {
		panic(fmt.Sprintf("Ошибка создания таблицы: %v", err))
	}

	return &userRepo{db: db}
}

func (r *userRepo) Create(u *domain.User) error {
	query := `INSERT INTO users (id, name, email, password_hash, role) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(query, u.ID, u.Name, u.Email, u.PasswordHash, u.Role)
	return err
}
