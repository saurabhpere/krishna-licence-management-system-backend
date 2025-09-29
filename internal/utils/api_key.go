package utils

import (
	"errors"
	"license-management-system/internal/models"
	"gorm.io/gorm"
)

// ValidateAPIKey validates an API key and returns the associated customer
func ValidateAPIKey(db *gorm.DB, apiKey string) (*models.Customer, error) {
	var customer models.Customer
	if err := db.Where("api_key = ?", apiKey).First(&customer).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("invalid API key")
		}
		return nil, err
	}
	return &customer, nil
}
