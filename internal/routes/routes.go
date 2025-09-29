package routes

import (
    "license-management-system/internal/handlers"
    "license-management-system/internal/middleware"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, h *handlers.Handlers, db *gorm.DB) {
	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

    // Frontend APIs
    setupFrontendRoutes(router, h, db)
	
	// SDK APIs
	setupSDKRoutes(router, h, db)
}

// setupFrontendRoutes configures frontend API routes
func setupFrontendRoutes(router *gin.Engine, h *handlers.Handlers, db *gorm.DB) {
	// Public authentication endpoints
	api := router.Group("/api")
	{
		// Customer authentication
		api.POST("/customer/login", h.Auth.CustomerLogin)
		api.POST("/customer/signup", h.Auth.CustomerSignup)
		
		// Admin authentication
		api.POST("/admin/login", h.Auth.AdminLogin)
	}

    // Protected frontend endpoints (JWT - primarily for admin and user profile)
    v1 := router.Group("/api/v1")
    v1.Use(middleware.JWTAuth())
    {
        // Profile
        v1.GET("/profile", h.Auth.GetProfile)

        // Subscription Pack Management (Admin only)
        packs := v1.Group("/packs")
        packs.Use(middleware.AdminOnly())
        {
            packs.POST("", h.SubscriptionPack.CreatePack)
            packs.GET("", h.SubscriptionPack.GetPacks)
            packs.GET("/:id", h.SubscriptionPack.GetPack)
            packs.PUT("/:id", h.SubscriptionPack.UpdatePack)
            packs.DELETE("/:id", h.SubscriptionPack.DeletePack)
        }

        // Customer Management (Admin only)
        customers := v1.Group("/customers")
        customers.Use(middleware.AdminOnly())
        {
            customers.POST("", h.Customer.CreateCustomer)
            customers.GET("", h.Customer.GetCustomers)
            customers.GET("/:id", h.Customer.GetCustomer)
            customers.PUT("/:id", h.Customer.UpdateCustomer)
            customers.DELETE("/:id", h.Customer.DeleteCustomer)
        }

        // Admin subscription operations
        adminSubs := v1.Group("/subscriptions")
        adminSubs.Use(middleware.AdminOnly())
        {
            adminSubs.GET("", h.Subscription.GetAllSubscriptions)
            adminSubs.PUT("/:id/approve", h.Subscription.ApproveSubscription)
            adminSubs.PUT("/:id/assign", h.Subscription.AssignSubscription)
            adminSubs.PUT("/:id/unassign", h.Subscription.UnassignSubscription)
        }
    }

    // Customer subscription operations secured with API Key (mandatory)
    customerSubs := router.Group("/api/v1/subscriptions")
    customerSubs.Use(middleware.CORS())
    customerSubs.Use(middleware.APIKeyAuth(db))
    {
        customerSubs.POST("/request", h.Subscription.RequestSubscription)
        customerSubs.GET("/my-subscriptions", h.Subscription.GetCustomerSubscriptions)
        customerSubs.GET("/current", h.Subscription.GetCurrentSubscription)
        customerSubs.PUT("/deactivate", h.Subscription.DeactivateSubscription)
    }
}

// setupSDKRoutes configures SDK API routes
func setupSDKRoutes(router *gin.Engine, h *handlers.Handlers, db *gorm.DB) {
	// SDK authentication
	sdk := router.Group("/sdk")
	{
		sdk.POST("/auth/login", h.Auth.SDKLogin)
	}

	// SDK protected endpoints
	sdkV1 := router.Group("/sdk/v1")
	sdkV1.Use(middleware.APIKeyAuth(db))
	{
		// Subscription operations
		sdkV1.GET("/subscription", h.SDKSubscription.GetCurrentSubscriptionSDK)
		sdkV1.POST("/subscription/request", h.SDKSubscription.RequestSubscriptionSDK)
		sdkV1.PUT("/subscription/deactivate", h.SDKSubscription.DeactivateSubscriptionSDK)
		sdkV1.GET("/subscription/history", h.SDKSubscription.GetSubscriptionHistorySDK)
	}
}
