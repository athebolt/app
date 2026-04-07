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
