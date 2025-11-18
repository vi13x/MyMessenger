package main

import (
	"log"

	"MyMessenger/auth/config"
	"MyMessenger/auth/internal/database"
	"MyMessenger/auth/internal/handlers"
	"MyMessenger/auth/internal/repository"
	"MyMessenger/auth/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg)
	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	log.Println("Auth service running on port 8080")
	r.Run(":8080")
}
