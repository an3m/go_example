package main

import (
	"log"

	"task-management-system/internal/config"
	"task-management-system/internal/domain/services"
	"task-management-system/internal/infrastructure/database"
	"task-management-system/internal/infrastructure/handlers"
	"task-management-system/internal/infrastructure/middleware"
	infraRepos "task-management-system/internal/infrastructure/repositories"
	"task-management-system/internal/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode
	gin.SetMode(cfg.Server.GinMode)

	// Initialize database
	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run database migrations
	if err := database.AutoMigrate(db); err != nil {
		log.Fatal("Failed to run database migrations:", err)
	}

	// Initialize repositories
	userRepo := infraRepos.NewUserRepository(db)
	taskRepo := infraRepos.NewTaskRepository(db)

	// Initialize services
	jwtService := services.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expiry)
	userService := services.NewUserService(userRepo, jwtService)
	taskService := services.NewTaskService(taskRepo)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	taskHandler := handlers.NewTaskHandler(taskService)

	// Initialize middleware
	authMiddleware := middleware.AuthMiddleware(jwtService)
	corsMiddleware := middleware.CORSMiddleware(cfg.CORS.AllowedOrigins)

	// Initialize router
	router := gin.New()
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.RecoveryMiddleware())
	router.Use(corsMiddleware)

	// Setup routes
	routes.SetupRoutes(router, userHandler, taskHandler, authMiddleware)

	// Start server
	port := cfg.Server.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}




