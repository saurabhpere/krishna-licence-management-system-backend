package handlers

import (
	"gorm.io/gorm"
)

// Handlers contains all handler instances
type Handlers struct {
	Auth             *AuthHandler
	SubscriptionPack *SubscriptionPackHandler
	Customer         *CustomerHandler
	Subscription     *SubscriptionHandler
	SDKSubscription  *SDKSubscriptionHandler
}

// New creates a new Handlers instance with all handlers
func New(db *gorm.DB) *Handlers {
	return &Handlers{
		Auth:             NewAuthHandler(db),
		SubscriptionPack: NewSubscriptionPackHandler(db),
		Customer:         NewCustomerHandler(db),
		Subscription:     NewSubscriptionHandler(db),
		SDKSubscription:  NewSDKSubscriptionHandler(db),
	}
}
