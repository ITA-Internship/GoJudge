package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/httperr"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

// userDTO is the GET /api/v1/me response body (SPEC-F01 7.1).
// Email and DisplayName have no omitempty: an absent value is sent as null.
type userDTO struct {
	ID          string    `json:"id"`
	Email       *string   `json:"email"`
	DisplayName *string   `json:"display_name"`
	Role        user.Role `json:"role"`
}

// MeHandler returns the caller's own profile. It must be registered behind
// middleware.Authenticate, which puts the user into the request context.
func MeHandler(w http.ResponseWriter, r *http.Request) {
	userProfile, ok := auth.UserFromContext(r.Context())
	if !ok {
		httperr.Write(w, http.StatusUnauthorized, httperr.CodeUnauthorized, httperr.MessageAuthenticationRequired)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(userDTO{
		ID:          userProfile.ID,
		Email:       userProfile.Email,
		DisplayName: userProfile.DisplayName,
		Role:        userProfile.Role,
	})
}
