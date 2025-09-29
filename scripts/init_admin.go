package main

import (
	"fmt"
	"log"
	"license-management-system/internal/config"
	"license-management-system/internal/database"
	"license-management-system/internal/models"
	"license-management-system/internal/utils"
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

	// Check if admin already exists
	var adminUser models.User
	if err := db.Where("email = ? AND role = ?", "admin@example.com", "admin").First(&adminUser).Error; err == nil {
		fmt.Println("Admin user already exists")
		return
	}

	// Create admin user
	hashedPassword, err := utils.HashPassword("admin123")
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	adminUser = models.User{
		Email:        "admin@example.com",
		PasswordHash: hashedPassword,
		Role:         "admin",
	}

	if err := db.Create(&adminUser).Error; err != nil {
		log.Fatal("Failed to create admin user:", err)
	}

	fmt.Println("Admin user created successfully!")
	fmt.Println("Email: admin@example.com")
	fmt.Println("Password: admin123")
	fmt.Println("You can now login using the admin credentials.")
}
