package models

import (
	"time"

	"gorm.io/gorm"
)

// Tournament represents a golf event.
// Using GORM tags to ensure database constraints.
type Tournament struct {
	gorm.Model
	Name           string    `gorm:"size:255;not null" json:"name"`
	Location       string    `gorm:"size:255" json:"location"`
	Address        string    `json:"address"` // Specific street address
	StartTime      time.Time `json:"start_time"`
	IsPublic       bool      `json:"is_public" gorm:"default:false"`
	Status         string    `gorm:"default:'active'" json:"status"`
	OrganizationID uint      `gorm:"index"` // The "Tenant" owner
	CreatedBy      uint      // The specific User ID
}
