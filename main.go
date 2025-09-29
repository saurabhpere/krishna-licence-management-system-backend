package main

import (
	"log"
	"license-management-system/internal/config"
	"license-management-system/internal/database"
	"license-management-system/internal/handlers"
	"license-management-system/internal/middleware"
	"license-management-system/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Initialize(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Initialize handlers
	h := handlers.New(db)

	// Setup routes
	router := gin.Default()
	
	// Add CORS middleware
	router.Use(middleware.CORS())
	
	// Setup API routes
	routes.SetupRoutes(router, h, db)

	// Start server
	log.Printf("Starting server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
