package handlers

import (
	"net/http"

	"github.com/opentaikai/app/internal/database"
)

// TmplData simplifies passing data to templates and ensures
// common fields like IsLoggedIn are always present.
func TmplData(r *http.Request, extra map[string]interface{}) map[string]interface{} {
	if extra == nil {
		extra = make(map[string]interface{})
	}

	// Check if user is logged in via session
	val := database.SessionManager.Get(r.Context(), "userID")
	extra["IsLoggedIn"] = (val != nil)

	return extra
}
