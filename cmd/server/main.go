package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/opentaikai/app/internal/database"
	"github.com/opentaikai/app/internal/handlers"
	"github.com/opentaikai/app/internal/models"
)

func main() {
	// Initialize Database
	database.Init()
	database.InitSession()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	// LoadAndSave automatically handles session cookies for every request
	r.Use(database.SessionManager.LoadAndSave)

	// Main Dashboard Route
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		var tournaments []models.Tournament
		database.DB.Find(&tournaments)

		// Parsing layout and index for the content area
		tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/index.html"))
		tmpl.ExecuteTemplate(w, "layout", map[string]interface{}{
			"Tournaments": tournaments,
		})
	})

	r.Get("/", handlers.ListTournaments)
	r.Post("/tournaments", handlers.CreateTournament)
	r.Get("/logout", handlers.HandleLogout)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
