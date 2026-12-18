package auth0

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/auth0/go-jwt-middleware/v3/validator"

	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

// KeyFunc supplies the public key or key set used to verify JWT signatures.
type KeyFunc func(ctx context.Context) (any, error)

type customClaims struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (c *customClaims) Validate(_ context.Context) error {
	return nil
}

type keyRefresher interface {
	Refresh(ctx context.Context) (bool, error)
}

// Validator implements auth.TokenValidator using Auth0's JWT middleware validator.
type Validator struct {
	inner     *validator.Validator
	refresher keyRefresher
}

var _ auth.TokenValidator = (*Validator)(nil)

// NewJWKSValidator creates a Validator backed by a resilient JWKSProvider,
// including a single bounded key-set refresh when an unknown key ID is encountered.
func NewJWKSValidator(cfg Config, provider *JWKSProvider) (*Validator, error) {
	if provider == nil {
		return nil, errors.New("auth0: jwks provider is required")
	}
	v, err := NewValidator(cfg, provider.KeyFunc)
	if err != nil {
		return nil, err
	}
	v.refresher = provider
	return v, nil
}

// NewValidator creates a Validator configured for RS256 tokens using keyFunc.
func NewValidator(cfg Config, keyFunc KeyFunc) (*Validator, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if keyFunc == nil {
		return nil, errors.New("auth0: keyFunc is required")
	}

	inner, err := validator.New(
		validator.WithKeyFunc(keyFunc),
		validator.WithAlgorithm(validator.RS256),
		validator.WithIssuer(cfg.Issuer),
		validator.WithAudience(cfg.Audience),
		validator.WithAllowedClockSkew(cfg.AllowedClockSkew),
		validator.WithCustomClaims(func() validator.CustomClaims { return &customClaims{} }),
	)
	if err != nil {
		return nil, fmt.Errorf("auth0: init jwt validator: %w", err)
	}

	return &Validator{inner: inner}, nil
}

// ValidateToken verifies rawToken and returns normalized identity claims.
func (v *Validator) ValidateToken(ctx context.Context, rawToken string) (user.IdentityClaims, error) {
	rawClaims, err := v.inner.ValidateToken(ctx, rawToken)
	if err != nil && v.refresher != nil && !errors.Is(err, auth.ErrJWKSUnavailable) && isUnknownKeyError(err) {
		if refreshed, refreshErr := v.refresher.Refresh(ctx); refreshErr == nil && refreshed {
			rawClaims, err = v.inner.ValidateToken(ctx, rawToken)
		}
	}
	if err != nil {
		return user.IdentityClaims{}, mapValidationError(err)
	}
	validated, ok := rawClaims.(*validator.ValidatedClaims)
	if !ok || validated == nil {
		return user.IdentityClaims{}, auth.ErrInvalidToken
	}

	subject := validated.RegisteredClaims.Subject
	if strings.TrimSpace(subject) == "" || strings.ContainsRune(subject, '\x00') || utf8.RuneCountInString(subject) > user.MaxSubjectLen {
		return user.IdentityClaims{}, auth.ErrMissingSubject
	}

	var email, displayName *string
	if custom, ok := validated.CustomClaims.(*customClaims); ok && custom != nil {
		email = user.NormalizeEmail(custom.Email)
		displayName = user.NormalizeDisplayName(custom.Name)
	}

	return user.IdentityClaims{
		Subject:     subject,
		Email:       email,
		DisplayName: displayName,
	}, nil
}

func mapValidationError(err error) error {
	if errors.Is(err, auth.ErrJWKSUnavailable) {
		return auth.ErrJWKSUnavailable
	}
	if errors.Is(err, auth.ErrMissingSubject) {
		return auth.ErrMissingSubject
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, `"exp"`) || strings.Contains(msg, "expired"):
		return auth.ErrTokenExpired
	case strings.Contains(msg, `"aud"`) || strings.Contains(msg, "audience"):
		return auth.ErrInvalidAudience
	case strings.Contains(msg, `"iss"`) || strings.Contains(msg, "issuer"):
		return auth.ErrInvalidIssuer
	case strings.Contains(msg, "signature") || strings.Contains(msg, "verification"):
		return auth.ErrInvalidSignature
	default:
		return auth.ErrInvalidToken
	}
}

func isUnknownKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "verification") ||
		strings.Contains(msg, "signature") ||
		strings.Contains(msg, "key") ||
		strings.Contains(msg, "kid")
}
