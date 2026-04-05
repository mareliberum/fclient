// Transport Card Payment Authorization API
//
// REST API server for authorizing payments with MIFARE transport cards.
//
//	@title           Transport Card Payment Authorization API
//	@version         1.0
//	@description     REST API server for authorizing payments with MIFARE transport cards.
//
//	@contact.name   API Support
//	@contact.email  support@example.com
//
//	@license.name  MIT
//
//	@host      localhost:8443
//	@BasePath  /api/v1
//
//	@securityDefinitions.apikey BearerAuth
//	@in header
//	@name Authorization
//	@description JWT Bearer token. Format: "Bearer <token>"
package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"transport_card_api/internal/config"
	"transport_card_api/internal/database"
	"transport_card_api/internal/handlers"
	"transport_card_api/internal/middleware"
	"transport_card_api/internal/repository"
	migrationsembed "transport_card_api/migrations_embed"

	_ "transport_card_api/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db, migrationsembed.FS); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	keyRepo := repository.NewKeyRepository(db)
	userRepo := repository.NewUserRepository(db)
	terminalRepo := repository.NewTerminalRepository(db)
	cardRepo := repository.NewCardRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	authHandler := handlers.NewAuthHandler(userRepo, cfg.JWTSecret)
	keyHandler := handlers.NewKeyHandler(keyRepo)
	userHandler := handlers.NewUserHandler(userRepo)
	terminalHandler := handlers.NewTerminalHandler(terminalRepo)
	cardHandler := handlers.NewCardHandler(cardRepo)
	transactionHandler := handlers.NewTransactionHandler(transactionRepo)
	paymentHandler := handlers.NewPaymentHandler(cardRepo, terminalRepo, transactionRepo, keyRepo)

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.HEAD("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.Me)
		}

		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			protected.GET("/keys", keyHandler.List)
			protected.GET("/keys/:id", keyHandler.Get)

			adminKeys := protected.Group("")
			adminKeys.Use(middleware.AdminOnly())
			{
				adminKeys.POST("/keys", keyHandler.Create)
				adminKeys.PUT("/keys/:id", keyHandler.Update)
				adminKeys.DELETE("/keys/:id", keyHandler.Delete)
			}

			adminUsers := protected.Group("")
			adminUsers.Use(middleware.AdminOnly())
			{
				adminUsers.GET("/users", userHandler.List)
				adminUsers.POST("/users", userHandler.Create)
				adminUsers.DELETE("/users/:id", userHandler.Delete)
			}
			protected.GET("/users/:id", userHandler.Get)
			protected.PUT("/users/:id", userHandler.Update)
			protected.PUT("/users/:id/password", userHandler.ChangePassword)

			protected.GET("/terminals", terminalHandler.List)
			protected.GET("/terminals/:id", terminalHandler.Get)
			adminTerminals := protected.Group("")
			adminTerminals.Use(middleware.AdminOnly())
			{
				adminTerminals.POST("/terminals", terminalHandler.Create)
				adminTerminals.PUT("/terminals/:id", terminalHandler.Update)
				adminTerminals.DELETE("/terminals/:id", terminalHandler.Delete)
			}

			protected.GET("/cards", cardHandler.List)
			protected.GET("/cards/:id", cardHandler.Get)
			protected.GET("/cards/:id/transactions", transactionHandler.ListByCard)
			adminCards := protected.Group("")
			adminCards.Use(middleware.AdminOnly())
			{
				adminCards.POST("/cards", cardHandler.Create)
				adminCards.PUT("/cards/:id", cardHandler.Update)
				adminCards.DELETE("/cards/:id", cardHandler.Delete)
			}

			protected.GET("/transactions", transactionHandler.List)
			protected.GET("/transactions/:id", transactionHandler.Get)

			protected.POST("/payment/authorize", paymentHandler.Authorize)
			protected.GET("/payment/keys", paymentHandler.LoadKeys)
		}

		v1.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	log.Printf("Server starting on port %s", cfg.ServerPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := router.Run(":" + cfg.ServerPort); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")
}
