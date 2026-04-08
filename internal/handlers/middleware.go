package handlers

import (
	"net/http"

	"github.com/opentaikai/app/internal/database"
)

// RequireAuth is a middleware that ensures the user is logged in.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for userID in the session
		val := database.SessionManager.Get(r.Context(), "userID")

		var userID uint
		if val != nil {
			// Cast the value to uint (the type GORM uses for IDs)
			if id, ok := val.(uint); ok {
				userID = id
			}
		}

		if userID == 0 {
			// Redirect to register if not authenticated
			http.Redirect(w, r, "/register", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	})
}
