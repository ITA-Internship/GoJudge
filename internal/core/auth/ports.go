package auth

import (
	"context"

	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

// TokenValidator validates a raw bearer token and returns normalized identity claims.
type TokenValidator interface {
	ValidateToken(ctx context.Context, rawToken string) (user.IdentityClaims, error)
}

// Authenticator validates a raw access token and resolves the local caller user.
type Authenticator interface {
	Authenticate(ctx context.Context, rawToken string) (user.User, error)
}
