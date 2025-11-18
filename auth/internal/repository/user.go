package repository

import (
	"MyMessenger/auth/internal/models"
	"database/sql"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(username, hash string) error {
	_, err := r.db.Exec(
		"INSERT INTO users (username, password_hash) VALUES ($1, $2)",
		username, hash,
	)
	return err
}

func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	row := r.db.QueryRow(
		"SELECT id, username, password_hash FROM users WHERE username=$1",
		username,
	)

	user := &models.User{}
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash)

	return user, err
}
