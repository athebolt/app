package database

import (
	"log"

	"github.com/alexedwards/scs/v2"
	"github.com/opentaikai/app/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Init initializes the SQLite connection and runs auto-migrations.
// Switching to Postgres later only requires changing the driver here.
func Init() {
	var err error
	DB, err = gorm.Open(sqlite.Open("opentaikai.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection established")

	// Sync schema
	err = DB.AutoMigrate(
		&models.Organization{},
		&models.User{},
		&models.Tournament{},
	)

	if err != nil {
		log.Fatal("Migration failed:", err)
	}
}

// InitTestDB initializes an in-memory SQLite database for unit tests.
func InitTestDB() {
	var err error
	// In-memory database for isolated, fast testing
	DB, err = gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to test database:", err)
	}

	// Initialize SessionManager for tests to prevent nil pointer panic
	if SessionManager == nil {
		SessionManager = scs.New()
	}

	// Sync schema for the test instance
	DB.AutoMigrate(
		&models.Organization{},
		&models.User{},
		&models.Tournament{},
	)
}
