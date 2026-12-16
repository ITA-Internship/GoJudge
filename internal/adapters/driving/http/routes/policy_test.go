package routes_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/routes"
)

var ok200 = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
})

func TestRouteValidate(t *testing.T) {
	tests := []struct {
		name    string
		route   routes.Route
		wantErr error // nil: valid
	}{
		{
			name:  "public route",
			route: routes.Route{Method: http.MethodGet, Pattern: "/api/v1/problems", Access: routes.Public, Handler: ok200},
		},
		{
			name:  "authenticated route",
			route: routes.Route{Method: http.MethodGet, Pattern: "/api/v1/me", Access: routes.Authenticated, Handler: ok200},
		},
		{
			name:    "policy not set",
			route:   routes.Route{Method: http.MethodGet, Pattern: "/api/v1/me", Handler: ok200},
			wantErr: routes.ErrNoPolicy,
		},
		{
			name:    "unknown policy",
			route:   routes.Route{Method: http.MethodGet, Pattern: "/api/v1/me", Access: "admin", Handler: ok200},
			wantErr: routes.ErrNoPolicy,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.route.Validate()
			if tt.wantErr == nil && err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
