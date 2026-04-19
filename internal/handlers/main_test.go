package handlers

import (
	"os"
	"testing"

	"github.com/opentaikai/app/internal/database"
)

func TestMain(m *testing.M) {
	// Move to project root so templates/ and static/ are visible to all tests
	if err := os.Chdir("../../"); err != nil {
		panic("could not change directory to project root: " + err.Error())
	}

	// Initialize the environment (DB and SessionManager)
	database.InitTestDB()

	// Run all tests in the handlers package
	code := m.Run()

	os.Exit(code)
}
