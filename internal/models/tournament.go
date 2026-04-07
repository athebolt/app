package models

import "gorm.io/gorm"

// Tournament represents a golf event.
// Using GORM tags to ensure database constraints.
type Tournament struct {
	gorm.Model
	Name           string `gorm:"size:255;not null" json:"name"`
	Location       string `gorm:"size:255" json:"location"`
	StartDate      string `json:"start_date"`
	Status         string `gorm:"default:'active'" json:"status"`
	OrganizationID uint   `gorm:"index"` // The "Tenant" owner
	CreatedBy      uint   // The specific User ID
}
