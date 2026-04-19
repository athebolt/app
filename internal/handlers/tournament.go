package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"github.com/opentaikai/app/internal/database"
	"github.com/opentaikai/app/internal/models"
)

// CreateTournament handles the POST request from the HTMX form.
func CreateTournament(w http.ResponseWriter, r *http.Request) {
	// Get Org ID from session
	val := database.SessionManager.Get(r.Context(), "organizationID")
	var orgID uint
	if val != nil {
		switch v := val.(type) {
		case uint:
			orgID = v
		case int:
			orgID = uint(v)
		case float64:
			orgID = uint(v)
		}
	}
	valUser := database.SessionManager.Get(r.Context(), "userID")
	var userID uint
	if valUser != nil {
		if id, ok := valUser.(uint); ok {
			userID = id
		}
	}

	// Parse form data
	name := r.FormValue("name")
	location := r.FormValue("location")
	// Parse the datetime string from the HTML input
	layout := "2006-01-02T15:04"
	startTime, err := time.Parse(layout, r.FormValue("start_time"))
	if err != nil {
		startTime = time.Now() // Fallback if parsing fails
	}

	entryFee, _ := strconv.Atoi(r.FormValue("entry_fee"))
	prizePool, _ := strconv.Atoi(r.FormValue("prize_pool"))
	maxParts, _ := strconv.Atoi(r.FormValue("max_participants"))

	// Save to database
	tournament := models.Tournament{
		Name:            name,
		Location:        location,
		Address:         r.FormValue("address"),
		StartTime:       startTime,
		IsPublic:        r.FormValue("is_public") == "on",
		EntryFee:        entryFee,
		PrizePool:       prizePool,
		MaxParticipants: maxParts,
		ContactInfo:     r.FormValue("contact_info"),
		Description:     r.FormValue("description"),
		OrganizationID:  orgID,
		CreatedBy:       userID,
	}

	if err := database.DB.Create(&tournament).Error; err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/partials/tournament-card.html")
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "tournament-card", tournament)
	if err != nil {
		http.Error(w, "Execution error: "+err.Error(), http.StatusInternalServerError)
	}
}

// ListTournaments fetches tournaments for the user's organization and renders the dashboard.
func ListTournaments(w http.ResponseWriter, r *http.Request) {
	// Retrieve the Org ID from the session
	val := database.SessionManager.Get(r.Context(), "organizationID")

	var orgID uint
	if val != nil {
		switch v := val.(type) {
		case uint:
			orgID = v
		case int:
			orgID = uint(v)
		case float64:
			orgID = uint(v)
		}
	}

	var tournaments []models.Tournament
	var templateName string

	// If no orgID, redirect to register.
	if orgID != 0 {
		// LOGGED IN: Show organization's private dashboard
		database.DB.Where("organization_id = ?", orgID).Order("start_time asc").Find(&tournaments)
		templateName = "index.html" // Your existing dashboard template
	} else {
		// VISITOR: Show only public tournaments from everyone
		database.DB.Where("is_public = ?", true).Order("start_time asc").Find(&tournaments)
		templateName = "explore.html" // The visitor view we designed
	}

	// Prepare and render
	data := TmplData(r, map[string]interface{}{
		"Tournaments": tournaments,
	})

	// Render templates
	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/"+templateName,
		"templates/partials/tournament-card.html")
	if err != nil {
		http.Error(w, "Template parsing error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "layout", data)

	if err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
