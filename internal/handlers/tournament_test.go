package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/opentaikai/app/internal/database"
)

func TestCreateTournamentHandler(t *testing.T) {
	form := url.Values{}
	form.Add("name", "Orlando Open")
	form.Add("location", "Orlando")
	form.Add("entry_fee", "1000")
	form.Add("is_public", "on")

	req := httptest.NewRequest("POST", "/tournaments", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	// Mock the Session: Inject the organizationID and userID into the context
	ctx := context.WithValue(req.Context(), "organizationID", uint(1))
	ctx = context.WithValue(ctx, "userID", uint(1))

	ctx, _ = database.SessionManager.Load(ctx, "test-session-token")
	database.SessionManager.Put(ctx, "organizationID", uint(1))

	req = req.WithContext(ctx)
	rr := httptest.NewRecorder()

	// Call the handler
	CreateTournament(rr, req)

	// Assertions
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned %v; want %v. Body: %s", status, http.StatusOK, rr.Body.String())
	}

	if !strings.Contains(rr.Body.String(), "Orlando Open") {
		t.Errorf("Response body missing tournament name. Got: %s", rr.Body.String())
	}
}
