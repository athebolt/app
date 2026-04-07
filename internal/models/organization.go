package models

import "gorm.io/gorm"

// Organization represents a Tenant (a Golf Club or League).
type Organization struct {
	gorm.Model
	Name          string `gorm:"size:255;not null"`
	Slug          string `gorm:"size:255;uniqueIndex;not null"` // e.g., "pine-valley"
	BillingStatus string `gorm:"default:'active'"`              // For Lemon Squeezy integration
	Users         []User `gorm:"foreignKey:OrganizationID"`
}
