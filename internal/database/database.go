package database

import (
	"log"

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
