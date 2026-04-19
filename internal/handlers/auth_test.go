package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/opentaikai/app/internal/database"
	"github.com/opentaikai/app/internal/models"
	"golang.org/x/crypto/bcrypt"
)

// setupTestUser seeds the in-memory DB and returns the credentials
func setupTestUser(t *testing.T, email, password string) {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := models.User{
		Email:    email,
		Password: string(hashedPassword),
	}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("failed to seed test user: %v", err)
	}
}

// newTestRequest creates a POST request with form data and a loaded session
func newTestRequest(method, target string, form url.Values) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
	if method == "POST" {
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	}

	// Ensure session data is always present to prevent nil pointer panics
	ctx, _ := database.SessionManager.Load(req.Context(), "test-token")
	return req.WithContext(ctx)
}

func TestHandleLogin_Success(t *testing.T) {
	database.InitTestDB() // Refresh DB for isolation
	email, password := "example@example.com", "correct_password"
	setupTestUser(t, email, password)

	form := url.Values{}
	form.Add("email", email)
	form.Add("password", password)

	req := newTestRequest("POST", "/login", form)
	rr := httptest.NewRecorder()

	HandleLogin(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("expected 303, got %v", rr.Code)
	}
	if database.SessionManager.Get(req.Context(), "userID") == nil {
		t.Error("userID not set in session")
	}
}

func TestHandleLogin_Failure(t *testing.T) {
	database.InitTestDB()
	email, password := "example@example.com", "correct_password"
	setupTestUser(t, email, password)

	form := url.Values{}
	form.Add("email", email)
	form.Add("password", "wrong_password")

	req := newTestRequest("POST", "/login", form)
	rr := httptest.NewRecorder()

	HandleLogin(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %v", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "Invalid email or password") {
		t.Error("error message missing from body")
	}
}

func TestHandleLogout(t *testing.T) {
	database.InitTestDB()

	req := newTestRequest("GET", "/logout", nil)
	rr := httptest.NewRecorder()

	HandleLogout(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("expected 303 redirect to login, got %v", rr.Code)
	}
}
