package database

import (
	"database/sql"

	"MyMessenger/auth/config"
	_ "github.com/lib/pq"
)

func Connect(cfg *config.Config) (*sql.DB, error) {
	return sql.Open("postgres", cfg.DB_URL)
}
