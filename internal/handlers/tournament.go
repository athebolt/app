package handlers

import (
	"html/template"
	"net/http"

	"github.com/opentaikai/app/internal/database"
	"github.com/opentaikai/app/internal/models"
)

// CreateTournament handles the POST request from the HTMX form.
func CreateTournament(w http.ResponseWriter, r *http.Request) {
	// 1. Parse form data
	name := r.FormValue("name")
	location := r.FormValue("location")

	// 2. Save to database
	tournament := models.Tournament{
		Name:     name,
		Location: location,
	}
	database.DB.Create(&tournament)

	// 3. Return ONLY the tournament card fragment
	// This prevents reloading the whole page.
	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	tmpl.ExecuteTemplate(w, "tournament-card", tournament)
}

// ListTournaments fetches tournaments for the user's organization and renders the dashboard.
func ListTournaments(w http.ResponseWriter, r *http.Request) {
	var tournaments []models.Tournament

	// In the future, we will get the organization ID from the session.
	// For now, we fetch all.
	// database.DB.Where("organization_id = ?", currentOrgID).Find(&tournaments)
	result := database.DB.Find(&tournaments)
	if result.Error != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Prepare data for the template
	data := map[string]interface{}{
		"Tournaments": tournaments,
	}

	// Parse both layout and index to support the full page shell
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/index.html")
	if err != nil {
		http.Error(w, "Template parsing error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Execute the "layout" defined in layout.html
	err = tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
