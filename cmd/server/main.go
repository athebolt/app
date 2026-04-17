package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/opentaikai/app/internal/database"
	"github.com/opentaikai/app/internal/handlers"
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

	// Application Routes
	r.Get("/register", handlers.ShowRegister)
	r.Post("/register", handlers.HandleRegister)
	r.Get("/login", handlers.ShowLogin)
	r.Post("/login", handlers.HandleLogin)

	// Authentication Routes
	// Protected Routes (Require Login)
	r.Group(func(r chi.Router) {
		r.Use(handlers.RequireAuth)
		r.Get("/", handlers.ListTournaments)
		r.Post("/tournaments", handlers.CreateTournament)
		r.Get("/logout", handlers.HandleLogout)
	})

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
