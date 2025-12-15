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

	db, err := database.Connect(cfg) //iyg
	if err != nil {

		log.Fatal("DB connection error:", err)
	}

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg)
	authHandler := handlers.NewAuthHandler(authService)

	r := gin.Default()

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("Auth service running on port 8080")
	r.Run(":8080")
}
