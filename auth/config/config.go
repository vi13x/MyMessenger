package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_URL  string
	JWT_KEY string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		DB_URL:  os.Getenv("DB_URL"),
		JWT_KEY: os.Getenv("JWT_KEY"),
	}

	if cfg.DB_URL == "" || cfg.JWT_KEY == "" {
		log.Fatal("Missing environment variables: DB_URL or JWT_KEY")
	}

	return cfg
}

//соси хуй
