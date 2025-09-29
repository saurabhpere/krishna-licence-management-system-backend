package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents the authentication table for both admin and customer users
type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Email        string    `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash string    `json:"-" gorm:"not null"`
	Role         string    `json:"role" gorm:"type:varchar(20);default:'customer'"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Customer represents customer profile information
type Customer struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"uniqueIndex;not null"`
	User      User           `json:"user" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Name      string         `json:"name" gorm:"not null"`
	Phone     string         `json:"phone"`
	APIKey    string         `json:"api_key" gorm:"uniqueIndex"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// SubscriptionPack represents available subscription plans
type SubscriptionPack struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	Name           string         `json:"name" gorm:"not null"`
	Description    string         `json:"description"`
	SKU            string         `json:"sku" gorm:"uniqueIndex;not null"`
	Price          float64        `json:"price" gorm:"type:decimal(10,2);not null"`
	ValidityMonths int            `json:"validity_months" gorm:"not null;check:validity_months >= 1 AND validity_months <= 12"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// Subscription represents subscription assignments and lifecycle
type Subscription struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	CustomerID    uint      `json:"customer_id" gorm:"not null"`
	Customer      Customer  `json:"customer" gorm:"foreignKey:CustomerID;constraint:OnDelete:CASCADE"`
	PackID        uint      `json:"pack_id" gorm:"not null"`
	Pack          SubscriptionPack `json:"pack" gorm:"foreignKey:PackID;constraint:OnDelete:CASCADE"`
	Status        string    `json:"status" gorm:"type:varchar(20);default:'requested'"`
	RequestedAt   time.Time `json:"requested_at"`
	ApprovedAt    *time.Time `json:"approved_at"`
	AssignedAt    *time.Time `json:"assigned_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	DeactivatedAt *time.Time `json:"deactivated_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Request/Response DTOs

// LoginRequest represents login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// SignupRequest represents customer signup request
type SignupRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	Token    string    `json:"token,omitempty"`
	APIKey   string    `json:"api_key,omitempty"`
	User     User      `json:"user"`
	Customer *Customer `json:"customer,omitempty"`
}

// SubscriptionPackRequest represents subscription pack creation/update request
type SubscriptionPackRequest struct {
	Name           string  `json:"name" binding:"required"`
	Description    string  `json:"description"`
	SKU            string  `json:"sku" binding:"required"`
	Price          float64 `json:"price" binding:"required,min=0"`
	ValidityMonths int     `json:"validity_months" binding:"required,min=1,max=12"`
}

// CustomerRequest represents customer creation/update request
type CustomerRequest struct {
	Name  string `json:"name" binding:"required"`
	Phone string `json:"phone"`
}

// SubscriptionRequest represents subscription assignment request
type SubscriptionRequest struct {
	PackID uint `json:"pack_id" binding:"required"`
}

// PaginationRequest represents pagination parameters
type PaginationRequest struct {
	Page     int    `form:"page,default=1" binding:"min=1"`
	Limit    int    `form:"limit,default=10" binding:"min=1,max=100"`
	Search   string `form:"search"`
	SortBy   string `form:"sort_by,default=created_at"`
	SortDir  string `form:"sort_dir,default=desc"`
}

// PaginationResponse represents paginated response
type PaginationResponse struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// APIResponse represents standard API response
type APIResponse struct {
	Success    bool                   `json:"success"`
	Data       interface{}            `json:"data,omitempty"`
	Pagination *PaginationResponse    `json:"pagination,omitempty"`
	Message    string                 `json:"message,omitempty"`
	Error      string                 `json:"error,omitempty"`
}
