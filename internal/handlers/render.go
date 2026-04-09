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

	// Auth status
	val := database.SessionManager.Get(r.Context(), "userID")
	extra["IsLoggedIn"] = (val != nil)

	// Flash Message: Pop retrieves the value and then removes it from the session
	extra["Flash"] = database.SessionManager.PopString(r.Context(), "flash")

	return extra
}
