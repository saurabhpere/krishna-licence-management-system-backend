package handlers

import (
    "net/http"
    "strconv"
    "time"

    "license-management-system/internal/models"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

// SubscriptionHandler handles subscription operations
type SubscriptionHandler struct {
	db *gorm.DB
}

// NewSubscriptionHandler creates a new subscription handler
func NewSubscriptionHandler(db *gorm.DB) *SubscriptionHandler {
	return &SubscriptionHandler{db: db}
}

// getCustomerFromContext tries API key auth first, then falls back to JWT user mapping
func (h *SubscriptionHandler) getCustomerFromContext(c *gin.Context) (*models.Customer, error) {
    if custVal, exists := c.Get("customer"); exists {
        if customer, ok := custVal.(*models.Customer); ok {
            return customer, nil
        }
    }
    if custIDVal, exists := c.Get("customer_id"); exists {
        if custID, ok := custIDVal.(uint); ok {
            var customer models.Customer
            if err := h.db.First(&customer, custID).Error; err == nil {
                return &customer, nil
            }
        }
    }
    if userID, exists := c.Get("user_id"); exists {
        var customer models.Customer
        if err := h.db.Where("user_id = ?", userID).First(&customer).Error; err == nil {
            return &customer, nil
        } else {
            return nil, err
        }
    }
    return nil, gorm.ErrRecordNotFound
}

// RequestSubscription handles customer subscription requests
func (h *SubscriptionHandler) RequestSubscription(c *gin.Context) {

	var req models.SubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request format",
		})
		return
	}

    // Get customer (API key or JWT)
    customer, err := h.getCustomerFromContext(c)
    if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Customer profile not found",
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
    if err := h.db.Where("customer_id = ? AND status IN ?", customer.ID, []string{"active", "approved"}).First(&existingSubscription).Error; err == nil {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "Customer already has an active or pending subscription",
		})
		return
	}

	// Create subscription request
	subscription := models.Subscription{
		CustomerID:  customer.ID,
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

// GetCustomerSubscriptions retrieves customer's subscriptions
func (h *SubscriptionHandler) GetCustomerSubscriptions(c *gin.Context) {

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

    // Get customer (API key or JWT)
    customer, err := h.getCustomerFromContext(c)
    if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Customer profile not found",
		})
		return
	}

	offset := (pagination.Page - 1) * pagination.Limit

	var subscriptions []models.Subscription
	var total int64

    query := h.db.Model(&models.Subscription{}).Where("customer_id = ?", customer.ID).Preload("Pack")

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

// GetCurrentSubscription retrieves customer's current active subscription
func (h *SubscriptionHandler) GetCurrentSubscription(c *gin.Context) {

    // Get customer (API key or JWT)
    customer, err := h.getCustomerFromContext(c)
    if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Customer profile not found",
		})
		return
	}

	// Get active subscription
	var subscription models.Subscription
    if err := h.db.Where("customer_id = ? AND status = ?", customer.ID, "active").Preload("Pack").First(&subscription).Error; err != nil {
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

// DeactivateSubscription deactivates customer's current active subscription
func (h *SubscriptionHandler) DeactivateSubscription(c *gin.Context) {

    // Get customer (API key or JWT)
    customer, err := h.getCustomerFromContext(c)
    if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Customer profile not found",
		})
		return
	}

	// Get active subscription
	var subscription models.Subscription
	if err := h.db.Where("customer_id = ? AND status = ?", customer.ID, "active").First(&subscription).Error; err != nil {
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
	subscription.DeactivatedAt = &[]time.Time{time.Now()}[0]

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

// Admin operations

// GetAllSubscriptions retrieves all subscriptions with pagination (admin only)
func (h *SubscriptionHandler) GetAllSubscriptions(c *gin.Context) {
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

	query := h.db.Model(&models.Subscription{}).Preload("Pack").Preload("Customer.User")
	countQuery := h.db.Model(&models.Subscription{})

	// Apply search filter
	if pagination.Search != "" {
		query = query.Joins("LEFT JOIN customers ON subscriptions.customer_id = customers.id").
			Joins("LEFT JOIN users ON customers.user_id = users.id").
			Where("customers.name LIKE ? OR users.email LIKE ? OR subscriptions.status LIKE ?",
				"%"+pagination.Search+"%", "%"+pagination.Search+"%", "%"+pagination.Search+"%")
		countQuery = countQuery.Joins("LEFT JOIN customers ON subscriptions.customer_id = customers.id").
			Joins("LEFT JOIN users ON customers.user_id = users.id").
			Where("customers.name LIKE ? OR users.email LIKE ? OR subscriptions.status LIKE ?",
				"%"+pagination.Search+"%", "%"+pagination.Search+"%", "%"+pagination.Search+"%")
	}

	// Count total
	if err := countQuery.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to count subscriptions",
		})
		return
	}

	// Apply sorting and pagination
	orderBy := "subscriptions." + pagination.SortBy + " " + pagination.SortDir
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

// ApproveSubscription approves a subscription request (admin only)
func (h *SubscriptionHandler) ApproveSubscription(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid subscription ID",
		})
		return
	}

	var subscription models.Subscription
	if err := h.db.Preload("Pack").First(&subscription, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Subscription not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve subscription",
			})
		}
		return
	}

	if subscription.Status != "requested" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Only requested subscriptions can be approved",
		})
		return
	}

	// Check if customer has any active subscriptions
	var activeCount int64
	if err := h.db.Model(&models.Subscription{}).Where("customer_id = ? AND status = ?", subscription.CustomerID, "active").Count(&activeCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to check active subscriptions",
		})
		return
	}

	if activeCount > 0 {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "Customer already has an active subscription",
		})
		return
	}

	// Approve subscription
	subscription.Status = "approved"
	now := time.Now()
	subscription.ApprovedAt = &now

	if err := h.db.Save(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to approve subscription",
		})
		return
	}

	// Load with relations
	h.db.Preload("Pack").Preload("Customer").First(&subscription, subscription.ID)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    subscription,
		Message: "Subscription approved successfully",
	})
}

// AssignSubscription assigns an approved subscription (admin only)
func (h *SubscriptionHandler) AssignSubscription(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid subscription ID",
		})
		return
	}

	var subscription models.Subscription
	if err := h.db.Preload("Pack").First(&subscription, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Subscription not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve subscription",
			})
		}
		return
	}

	if subscription.Status != "approved" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Only approved subscriptions can be assigned",
		})
		return
	}

	// Check if customer has any active subscriptions
	var activeCount int64
	if err := h.db.Model(&models.Subscription{}).Where("customer_id = ? AND status = ?", subscription.CustomerID, "active").Count(&activeCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to check active subscriptions",
		})
		return
	}

	if activeCount > 0 {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "Customer already has an active subscription",
		})
		return
	}

	// Assign subscription
	subscription.Status = "active"
	now := time.Now()
	subscription.AssignedAt = &now
	
	// Calculate expiry date
	expiryDate := now.AddDate(0, subscription.Pack.ValidityMonths, 0)
	subscription.ExpiresAt = &expiryDate

	if err := h.db.Save(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to assign subscription",
		})
		return
	}

	// Load with relations
	h.db.Preload("Pack").Preload("Customer").First(&subscription, subscription.ID)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    subscription,
		Message: "Subscription assigned successfully",
	})
}

// UnassignSubscription unassigns an active subscription (admin only)
func (h *SubscriptionHandler) UnassignSubscription(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid subscription ID",
		})
		return
	}

	var subscription models.Subscription
	if err := h.db.First(&subscription, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Subscription not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve subscription",
			})
		}
		return
	}

	if subscription.Status != "active" {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Only active subscriptions can be unassigned",
		})
		return
	}

	// Unassign subscription
	subscription.Status = "inactive"
	now := time.Now()
	subscription.DeactivatedAt = &now

	if err := h.db.Save(&subscription).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to unassign subscription",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    subscription,
		Message: "Subscription unassigned successfully",
	})
}
