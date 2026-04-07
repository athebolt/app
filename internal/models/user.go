package models

import "gorm.io/gorm"

// Role constants for type-safety
const (
	RoleSystemAdmin = "system_admin"
	RoleOrganizer   = "organizer"
	RoleStaff       = "staff"
	RolePlayer      = "player"
)

type User struct {
	gorm.Model
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
	Role     string `gorm:"default:'player'"`
	// OrganizationID links users to a specific club/client (Multi-tenancy)
	OrganizationID uint `gorm:"index"`
}
