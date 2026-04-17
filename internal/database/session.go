package database

import (
	"log"
	"time"

	"github.com/alexedwards/scs/gormstore"
	"github.com/alexedwards/scs/v2"
)

var SessionManager *scs.SessionManager

// InitSession sets up the session manager using GORM for storage.
func InitSession() {
	SessionManager = scs.New()
	SessionManager.Lifetime = 24 * time.Hour
	SessionManager.Cookie.Persist = true
	SessionManager.Cookie.SameSite = 3   // Strict
	SessionManager.Cookie.Secure = false // Set to true in production with HTTPS

	if DB == nil {
		log.Fatal("Database must be initialized before SessionStore")
	}

	// Use GORM DB to store session data
	store, err := gormstore.New(DB)
	if err != nil {
		log.Fatal("Failed to initialize session store:", err)
	}

	SessionManager.Store = store
}
