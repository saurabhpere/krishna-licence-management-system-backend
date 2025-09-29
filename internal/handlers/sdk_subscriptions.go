package handlers

import (
	"net/http"
	"time"

	"license-management-system/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SDKSubscriptionHandler handles SDK-specific subscription operations
type SDKSubscriptionHandler struct {
	db *gorm.DB
}

// NewSDKSubscriptionHandler creates a new SDK subscription handler
func NewSDKSubscriptionHandler(db *gorm.DB) *SDKSubscriptionHandler {
	return &SDKSubscriptionHandler{db: db}
}

// GetCurrentSubscriptionSDK retrieves customer's current active subscription (SDK)
func (h *SDKSubscriptionHandler) GetCurrentSubscriptionSDK(c *gin.Context) {
	customer, _ := c.Get("customer")

	customerData := customer.(*models.Customer)

	// Get active subscription
	var subscription models.Subscription
	if err := h.db.Where("customer_id = ? AND status = ?", customerData.ID, "active").Preload("Pack").First(&subscription).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, models.APIResponse{
				Success: true,
				Data:    nil,
				Message: "No active subscription found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve subscription",
			})
		}
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    subscription,
	})
}

// RequestSubscriptionSDK handles customer subscription requests (SDK)
func (h *SDKSubscriptionHandler) RequestSubscriptionSDK(c *gin.Context) {
	customer, _ := c.Get("customer")
	customerData := customer.(*models.Customer)

	var req models.SubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request format",
		})
		return
	}

	// Check if pack exists
	var pack models.SubscriptionPack
	if err := h.db.First(&pack, req.PackID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Subscription pack not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve subscription pack",
			})
		}
		return
	}

	// Check if customer has any active or approved subscriptions
	var existingSubscription models.Subscription
	if err := h.db.Where("customer_id = ? AND status IN ?", customerData.ID, []string{"active", "approved"}).First(&existingSubscription).Error; err == nil {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "Customer already has an active or pending subscription",
		})
		return
	}

	// Create subscription request
	subscription := models.Subscription{
		CustomerID:  customerData.ID,
		PackID:      req.PackID,
		Status:      "requested",
		RequestedAt: time.Now(),
	}

	if err := h.db.Create(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create subscription request",
		})
		return
	}

	// Load with relations
	h.db.Preload("Pack").Preload("Customer").First(&subscription, subscription.ID)

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    subscription,
		Message: "Subscription request created successfully",
	})
}

// DeactivateSubscriptionSDK deactivates customer's current active subscription (SDK)
func (h *SDKSubscriptionHandler) DeactivateSubscriptionSDK(c *gin.Context) {
	customer, _ := c.Get("customer")
	customerData := customer.(*models.Customer)

	// Get active subscription
	var subscription models.Subscription
	if err := h.db.Where("customer_id = ? AND status = ?", customerData.ID, "active").First(&subscription).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "No active subscription found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve subscription",
			})
		}
		return
	}

	// Deactivate subscription
	subscription.Status = "inactive"
	now := time.Now()
	subscription.DeactivatedAt = &now

	if err := h.db.Save(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to deactivate subscription",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    subscription,
		Message: "Subscription deactivated successfully",
	})
}

// GetSubscriptionHistorySDK retrieves customer's subscription history (SDK)
func (h *SDKSubscriptionHandler) GetSubscriptionHistorySDK(c *gin.Context) {
	customer, _ := c.Get("customer")
	customerData := customer.(*models.Customer)

	var pagination models.PaginationRequest
	if err := c.ShouldBindQuery(&pagination); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid query parameters",
		})
		return
	}

	// Set defaults
	if pagination.Page == 0 {
		pagination.Page = 1
	}
	if pagination.Limit == 0 {
		pagination.Limit = 10
	}
	if pagination.SortBy == "" {
		pagination.SortBy = "created_at"
	}
	if pagination.SortDir == "" {
		pagination.SortDir = "desc"
	}

	offset := (pagination.Page - 1) * pagination.Limit

	var subscriptions []models.Subscription
	var total int64

	query := h.db.Model(&models.Subscription{}).Where("customer_id = ?", customerData.ID).Preload("Pack")

	// Count total
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to count subscriptions",
		})
		return
	}

	// Apply sorting and pagination
	orderBy := pagination.SortBy + " " + pagination.SortDir
	if err := query.Order(orderBy).Offset(offset).Limit(pagination.Limit).Find(&subscriptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to retrieve subscriptions",
		})
		return
	}

	totalPages := int((total + int64(pagination.Limit) - 1) / int64(pagination.Limit))

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    subscriptions,
		Pagination: &models.PaginationResponse{
			Page:       pagination.Page,
			Limit:      pagination.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}
