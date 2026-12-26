package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

func TestMeHandler_ReturnsProfile(t *testing.T) {
	email := "learner@example.com"
	name := "Learner"

	tests := []struct {
		name     string
		user     user.User
		wantBody string
	}{
		{
			name:     "full profile",
			user:     user.User{ID: "u1", Email: &email, DisplayName: &name, Role: user.RoleLearner},
			wantBody: `{"id":"u1","email":"learner@example.com","display_name":"Learner","role":"learner"}`,
		},
		{
			name:     "no email and display name are sent as null",
			user:     user.User{ID: "u2", Role: user.RoleAdministrator},
			wantBody: `{"id":"u2","email":null,"display_name":null,"role":"administrator"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Put the user into the context the same way the auth middleware does.
			req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
			req = req.WithContext(auth.WithUser(req.Context(), tc.user))
			rec := httptest.NewRecorder()

			MeHandler(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", got)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", got)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tc.wantBody {
				t.Fatalf("body = %s, want %s", got, tc.wantBody)
			}
		})
	}
}

func TestMeHandler_NoUserInContext(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	rec := httptest.NewRecorder()

	MeHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	want := `{"error":{"code":"unauthorized","message":"Authentication required."}}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Fatalf("body = %s, want %s", got, want)
	}
}
