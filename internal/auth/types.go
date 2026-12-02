package auth

import (
	"context"
	"strings"
	"unicode/utf8"
)

const (
	// MaxSubjectLen is the maximum allowed length of an identity provider subject claim.
	MaxSubjectLen = 255

	maxEmailLen       = 320
	maxDisplayNameLen = 100
)

// Role represents an application user role stored in PostgreSQL.
type Role string

const (
	RoleLearner       Role = "learner"
	RoleAdministrator Role = "administrator"
)

// User is the authenticated local user stored in the request context.
// It intentionally excludes the external auth subject.
type User struct {
	ID          string
	Email       *string
	DisplayName *string
	Role        Role
}

// IdentityClaims holds validated identity fields extracted from an access token.
type IdentityClaims struct {
	Subject     string
	Email       *string
	DisplayName *string
}

// UserProvisioner resolves or idempotently creates a local user for a validated identity.
type UserProvisioner interface {
	Provision(ctx context.Context, claims IdentityClaims) (User, error)
}

// NormalizeEmail returns nil when raw is empty or longer than 320 characters.
func NormalizeEmail(raw string) *string {
	if raw == "" || utf8.RuneCountInString(raw) > maxEmailLen {
		return nil
	}
	return &raw
}

// NormalizeDisplayName trims surrounding whitespace, returns nil if empty,
// and truncates values longer than 100 Unicode characters.
func NormalizeDisplayName(raw string) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	runes := []rune(trimmed)
	if len(runes) > maxDisplayNameLen {
		trimmed = string(runes[:maxDisplayNameLen])
	}
	return &trimmed
}
