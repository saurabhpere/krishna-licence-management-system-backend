package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"license-management-system/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SubscriptionPackHandler handles subscription pack operations
type SubscriptionPackHandler struct {
	db *gorm.DB
}

// NewSubscriptionPackHandler creates a new subscription pack handler
func NewSubscriptionPackHandler(db *gorm.DB) *SubscriptionPackHandler {
	return &SubscriptionPackHandler{db: db}
}

// CreatePack creates a new subscription pack
func (h *SubscriptionPackHandler) CreatePack(c *gin.Context) {
	var req models.SubscriptionPackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request format",
		})
		return
	}

	// Check if SKU already exists
	var existingPack models.SubscriptionPack
	if err := h.db.Where("sku = ?", req.SKU).First(&existingPack).Error; err == nil {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "SKU already exists",
		})
		return
	}

	pack := models.SubscriptionPack{
		Name:           req.Name,
		Description:    req.Description,
		SKU:            req.SKU,
		Price:          req.Price,
		ValidityMonths: req.ValidityMonths,
	}

	if err := h.db.Create(&pack).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create subscription pack",
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    pack,
		Message: "Subscription pack created successfully",
	})
}

// GetPacks retrieves all subscription packs with pagination
func (h *SubscriptionPackHandler) GetPacks(c *gin.Context) {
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

	var packs []models.SubscriptionPack
	var total int64

	query := h.db.Model(&models.SubscriptionPack{})
	countQuery := h.db.Model(&models.SubscriptionPack{})

	// Apply search filter
	if pagination.Search != "" {
		fmt.Printf("Search parameter: %s\n", pagination.Search)
		query = query.Where("name LIKE ? OR description LIKE ? OR sku LIKE ?",
			"%"+pagination.Search+"%", "%"+pagination.Search+"%", "%"+pagination.Search+"%")
		countQuery = countQuery.Where("name LIKE ? OR description LIKE ? OR sku LIKE ?",
			"%"+pagination.Search+"%", "%"+pagination.Search+"%", "%"+pagination.Search+"%")
	}

	// Count total
	if err := countQuery.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to count subscription packs",
		})
		return
	}

	// Apply sorting and pagination
	orderBy := pagination.SortBy + " " + pagination.SortDir
	if err := query.Order(orderBy).Offset(offset).Limit(pagination.Limit).Find(&packs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to retrieve subscription packs",
		})
		return
	}

	totalPages := int((total + int64(pagination.Limit) - 1) / int64(pagination.Limit))

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    packs,
		Pagination: &models.PaginationResponse{
			Page:       pagination.Page,
			Limit:      pagination.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// GetPack retrieves a specific subscription pack by ID
func (h *SubscriptionPackHandler) GetPack(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid pack ID",
		})
		return
	}

	var pack models.SubscriptionPack
	if err := h.db.First(&pack, uint(id)).Error; err != nil {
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

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    pack,
	})
}

// UpdatePack updates an existing subscription pack
func (h *SubscriptionPackHandler) UpdatePack(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid pack ID",
		})
		return
	}

	var req models.SubscriptionPackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request format",
		})
		return
	}

	var pack models.SubscriptionPack
	if err := h.db.First(&pack, uint(id)).Error; err != nil {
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

	// Check if SKU is being changed and if new SKU already exists
	if pack.SKU != req.SKU {
		var existingPack models.SubscriptionPack
		if err := h.db.Where("sku = ? AND id != ?", req.SKU, uint(id)).First(&existingPack).Error; err == nil {
			c.JSON(http.StatusConflict, models.APIResponse{
				Success: false,
				Error:   "SKU already exists",
			})
			return
		}
	}

	// Update pack
	pack.Name = req.Name
	pack.Description = req.Description
	pack.SKU = req.SKU
	pack.Price = req.Price
	pack.ValidityMonths = req.ValidityMonths

	if err := h.db.Save(&pack).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to update subscription pack",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    pack,
		Message: "Subscription pack updated successfully",
	})
}

// DeletePack soft deletes a subscription pack
func (h *SubscriptionPackHandler) DeletePack(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid pack ID",
		})
		return
	}

	var pack models.SubscriptionPack
	if err := h.db.First(&pack, uint(id)).Error; err != nil {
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

	// Check if pack has active subscriptions
	var activeCount int64
	if err := h.db.Model(&models.Subscription{}).Where("pack_id = ? AND status IN ?", uint(id), []string{"active", "approved"}).Count(&activeCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to check active subscriptions",
		})
		return
	}

	if activeCount > 0 {
		c.JSON(http.StatusConflict, models.APIResponse{
			Success: false,
			Error:   "Cannot delete pack with active subscriptions",
		})
		return
	}

	// Soft delete
	if err := h.db.Delete(&pack).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to delete subscription pack",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Subscription pack deleted successfully",
	})
}
