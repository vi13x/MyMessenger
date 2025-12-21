package main

import (
	"log"

	"MyMessenger/auth/config"
	"MyMessenger/auth/internal/database"
	"MyMessenger/auth/internal/handlers"
	"MyMessenger/auth/internal/middleware"
	"MyMessenger/auth/internal/repository"
	"MyMessenger/auth/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatal("DB ping error:", err)
	}

	// Repositories
	userRepo := repository.NewUserRepository(db)
	chatRepo := repository.NewChatRepository(db)
	messageRepo := repository.NewMessageRepository(db)

	// Services
	authService := service.NewAuthService(userRepo, cfg)
	chatService := service.NewChatService(chatRepo, messageRepo, userRepo)
	messageService := service.NewMessageService(messageRepo, chatRepo)

	// Handlers
	authHandler := handlers.NewAuthHandler(authService)
	chatHandler := handlers.NewChatHandler(chatService)
	messageHandler := handlers.NewMessageHandler(messageService)

	// Setup router
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Static files (serve from app directory in container)
	r.Static("/static", "./frontend")
	r.StaticFile("/", "./frontend/index.html")
	r.StaticFile("/register", "./frontend/register.html")
	r.StaticFile("/chat", "./frontend/chat.html")

	// Public routes
	r.POST("/api/register", authHandler.Register)
	r.POST("/api/login", authHandler.Login)
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg))
	{
		// Chat routes
		api.POST("/chats/private", chatHandler.CreatePrivateChat)
		api.POST("/chats/group", chatHandler.CreateGroupChat)
		api.GET("/chats", chatHandler.GetUserChats)
		api.GET("/chats/:id", chatHandler.GetChat)
		api.POST("/chats/:id/members", chatHandler.AddMember)
		api.DELETE("/chats/:id/members", chatHandler.RemoveMember)
		api.GET("/users/search", chatHandler.SearchUsers)

		// Message routes
		api.POST("/chats/:id/messages", messageHandler.SendMessage)
		api.GET("/chats/:id/messages", messageHandler.GetChatMessages)
		api.PUT("/messages/:id", messageHandler.UpdateMessage)
		api.DELETE("/messages/:id", messageHandler.DeleteMessage)
	}

	log.Println("Messenger service running on port 8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
