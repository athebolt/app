package handlers

import (
	"net/http"

	"github.com/opentaikai/app/internal/database"
	"github.com/opentaikai/app/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func RegisterOrganizer(w http.ResponseWriter, r *http.Request) {
	// 1. Create Organization first
	org := models.Organization{
		Name: r.FormValue("club_name"),
		Slug: r.FormValue("club_slug"),
	}
	database.DB.Create(&org)

	// 2. Hash Password
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(r.FormValue("password")), 12)

	// 3. Create User linked to Org
	user := models.User{
		Email:          r.FormValue("email"),
		Password:       string(hashedPassword),
		Role:           models.RoleOrganizer,
		OrganizationID: org.ID,
	}
	database.DB.Create(&user)

	// 4. Redirect to login or set session
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// HandleLogout clears the session and redirects to register
func HandleLogout(w http.ResponseWriter, r *http.Request) {
	err := database.SessionManager.Destroy(r.Context())
	if err != nil {
		http.Error(w, "Could not log out", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/register", http.StatusSeeOther)
}
