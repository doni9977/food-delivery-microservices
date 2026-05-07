package domain

// главная бизнес-модель пользователя
type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	Role         string
}

// описывает, какие методы должна иметь база данных
type UserRepository interface {
	Create(user *User) error
}
