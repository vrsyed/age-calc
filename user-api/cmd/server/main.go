package main

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"go.uber.org/zap"

	"github.com/example/user-api/config"
	db "github.com/example/user-api/db/sqlc"
	"github.com/example/user-api/internal/handler"
	"github.com/example/user-api/internal/logger"
	"github.com/example/user-api/internal/middleware"
	"github.com/example/user-api/internal/repository"
	"github.com/example/user-api/internal/routes"
	"github.com/example/user-api/internal/service"
)

func main() {
	// Load .env file (safe to ignore error)
	_ = godotenv.Load()

	// Load config (env vars or defaults)
	cfg := config.Load()

	// Initialize logger
	if err := logger.Init(); err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	zapLogger := logger.Log

	// Context
	ctx := context.Background()

	// Database connection
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		zapLogger.Fatal("failed to create database connection pool", zap.Error(err))
	}
	defer pool.Close()

	// Check DB connection
	if err := pool.Ping(ctx); err != nil {
		zapLogger.Fatal("failed to connect to database", zap.Error(err))
	}

	// SQLC queries
	queries := db.New(pool)

	// Dependency injection
	userRepo := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService, zapLogger)

	// Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	// Middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(zapLogger))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Routes
	routes.RegisterRoutes(app, userHandler)

	// Start server
	zapLogger.Info("starting server", zap.String("port", cfg.AppPort))
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		zapLogger.Fatal("server stopped", zap.Error(err))
	}
}

// errorHandler converts fiber errors into a consistent JSON error response.
func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "internal server error"

	if fe, ok := err.(*fiber.Error); ok {
		code = fe.Code
		message = fe.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}