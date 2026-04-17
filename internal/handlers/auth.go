package handlers

import (
	"html/template"
	"net/http"

	"github.com/opentaikai/app/internal/database"
	"github.com/opentaikai/app/internal/models"
	"golang.org/x/crypto/bcrypt"
)

// HandleLogout clears the session and redirects to register
func HandleLogout(w http.ResponseWriter, r *http.Request) {
	err := database.SessionManager.Destroy(r.Context())
	if err != nil {
		http.Error(w, "Could not log out", http.StatusInternalServerError)
		return
	}
	database.SessionManager.Put(r.Context(), "flash", "You have been logged out.")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// ShowRegister displays the signup page for new organizations.
func ShowRegister(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/register.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "layout", TmplData(r, nil))
}

// HandleRegister processes the registration of a new club and its first user.
func HandleRegister(w http.ResponseWriter, r *http.Request) {
	// Create the Organization
	org := models.Organization{
		Name: r.FormValue("organization_name"),
		Slug: r.FormValue("organization_name"), // Simple slug logic for MVP
	}
	database.DB.Create(&org)

	// Hash the user's password
	password := r.FormValue("password")
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	// Create the User (assigned as Organizer)
	user := models.User{
		Email:          r.FormValue("email"),
		Password:       string(hashedPassword),
		Role:           models.RoleOrganizer,
		OrganizationID: org.ID,
	}
	database.DB.Create(&user)

	// Set the session to log them in immediately
	database.SessionManager.Put(r.Context(), "userID", user.ID)
	database.SessionManager.Put(r.Context(), "organizationID", org.ID)
	database.SessionManager.Put(r.Context(), "flash", "Welcome to OpenTaikai! Your club has been registered.")

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ShowLogin displays the login form to the user.
func ShowLogin(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/login.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "layout", TmplData(r, nil))
}

// HandleLogin authenticates the user and starts a session.
func HandleLogin(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	var user models.User
	// Look up user by email
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// Verify the password hash
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		// Prepare data with the error message
		data := TmplData(r, map[string]interface{}{
			"Error": "Invalid email or password",
		})

		// Re-render the login page WITH the layout
		tmpl, err := template.ParseFiles("templates/layout.html", "templates/login.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Execute "layout" so the user sees the header, footer, and CSS
		tmpl.ExecuteTemplate(w, "layout", data)
		return
	}

	// Store user info in the session
	database.SessionManager.Put(r.Context(), "userID", uint(user.ID))
	database.SessionManager.Put(r.Context(), "organizationID", uint(user.OrganizationID))

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
