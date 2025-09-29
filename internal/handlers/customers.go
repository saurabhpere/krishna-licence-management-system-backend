package handlers

import (
	"net/http"
	"strconv"

	"license-management-system/internal/models"
	"license-management-system/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CustomerHandler handles customer management operations
type CustomerHandler struct {
	db *gorm.DB
}

// NewCustomerHandler creates a new customer handler
func NewCustomerHandler(db *gorm.DB) *CustomerHandler {
	return &CustomerHandler{db: db}
}

// CreateCustomer creates a new customer
func (h *CustomerHandler) CreateCustomer(c *gin.Context) {
	var req models.SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request format",
		})
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := h.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "User already exists",
		})
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to process password",
		})
		return
	}

	// Create user
	user := models.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         "customer",
	}

	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create user",
		})
		return
	}

	// Create customer profile
	customer := models.Customer{
		UserID: user.ID,
		Name:   req.Name,
		Phone:  req.Phone,
		APIKey: utils.GenerateAPIKey(),
	}

	if err := h.db.Create(&customer).Error; err != nil {
		// Rollback user creation
		h.db.Delete(&user)
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create customer profile",
		})
		return
	}

	// Load the user and customer with relations
	h.db.Preload("User").First(&customer, customer.ID)

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    customer,
		Message: "Customer created successfully",
	})
}

// GetCustomers retrieves all customers with pagination
func (h *CustomerHandler) GetCustomers(c *gin.Context) {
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

	var customers []models.Customer
	var total int64

	query := h.db.Model(&models.Customer{}).Preload("User")
	countQuery := h.db.Model(&models.Customer{})

	// Apply search filter
	if pagination.Search != "" {
		query = query.Where("name LIKE ? OR phone LIKE ?",
			"%"+pagination.Search+"%", "%"+pagination.Search+"%")
		countQuery = countQuery.Where("name LIKE ? OR phone LIKE ?",
			"%"+pagination.Search+"%", "%"+pagination.Search+"%")
	}

	// Count total
	if err := countQuery.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to count customers: " + err.Error(),
		})
		return
	}

	// Apply sorting and pagination
	orderBy := pagination.SortBy + " " + pagination.SortDir
	if err := query.Order(orderBy).Offset(offset).Limit(pagination.Limit).Find(&customers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to retrieve customers",
		})
		return
	}

	totalPages := int((total + int64(pagination.Limit) - 1) / int64(pagination.Limit))

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    customers,
		Pagination: &models.PaginationResponse{
			Page:       pagination.Page,
			Limit:      pagination.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// GetCustomer retrieves a specific customer by ID
func (h *CustomerHandler) GetCustomer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid customer ID",
		})
		return
	}

	var customer models.Customer
	if err := h.db.Preload("User").First(&customer, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Customer not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve customer",
			})
		}
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    customer,
	})
}

// UpdateCustomer updates an existing customer
func (h *CustomerHandler) UpdateCustomer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid customer ID",
		})
		return
	}

	var req models.CustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request format",
		})
		return
	}

	var customer models.Customer
	if err := h.db.Preload("User").First(&customer, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Customer not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve customer",
			})
		}
		return
	}

	// Update customer
	customer.Name = req.Name
	customer.Phone = req.Phone

	if err := h.db.Save(&customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to update customer",
		})
		return
	}

	// Reload with relations
	h.db.Preload("User").First(&customer, customer.ID)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    customer,
		Message: "Customer updated successfully",
	})
}

// DeleteCustomer soft deletes a customer
func (h *CustomerHandler) DeleteCustomer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid customer ID",
		})
		return
	}

	var customer models.Customer
	if err := h.db.First(&customer, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Customer not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve customer",
			})
		}
		return
	}

	// Check if customer has active subscriptions
	var activeCount int64
	if err := h.db.Model(&models.Subscription{}).Where("customer_id = ? AND status IN ?", uint(id), []string{"active", "approved"}).Count(&activeCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to check active subscriptions",
		})
		return
	}

	if activeCount > 0 {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "Cannot delete customer with active subscriptions",
		})
		return
	}

	// Soft delete customer
	if err := h.db.Delete(&customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to delete customer",
		})
		return
	}

	// Also soft delete the associated user
	if err := h.db.Delete(&models.User{}, customer.UserID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to delete user account",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Customer deleted successfully",
	})
}
