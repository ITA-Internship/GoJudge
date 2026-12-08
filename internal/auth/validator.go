package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/auth0/go-jwt-middleware/v3/validator"
)

// KeyFunc supplies the public key or key set used to verify JWT signatures.
type KeyFunc func(ctx context.Context) (any, error)

// TokenValidator validates a raw bearer token and returns normalized identity claims.
type TokenValidator interface {
	ValidateToken(ctx context.Context, rawToken string) (IdentityClaims, error)
}

type customClaims struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (c *customClaims) Validate(_ context.Context) error {
	return nil
}

// Validator wraps the Auth0 JWT validator with GoJudge claim rules.
type Validator struct {
	inner     *validator.Validator
	refresher keyRefresher
}

type keyRefresher interface {
	Refresh(ctx context.Context) (bool, error)
}

// NewJWKSValidator creates a Validator backed by a resilient JWKSProvider,
// including a single bounded key-set refresh when an unknown key ID is encountered.
func NewJWKSValidator(cfg Config, provider *JWKSProvider) (*Validator, error) {
	if provider == nil {
		return nil, errors.New("auth: jwks provider is required")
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
		return nil, errors.New("auth: keyFunc is required")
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
		return nil, fmt.Errorf("auth: init jwt validator: %w", err)
	}

	return &Validator{inner: inner}, nil
}

// ValidateToken verifies rawToken and returns the normalized identity claims.
func (v *Validator) ValidateToken(ctx context.Context, rawToken string) (IdentityClaims, error) {
	rawClaims, err := v.inner.ValidateToken(ctx, rawToken)
	if err != nil && v.refresher != nil && !errors.Is(err, ErrJWKSUnavailable) && isUnknownKeyError(err) {
		if refreshed, refreshErr := v.refresher.Refresh(ctx); refreshErr == nil && refreshed {
			rawClaims, err = v.inner.ValidateToken(ctx, rawToken)
		}
	}
	if err != nil {
		return IdentityClaims{}, err
	}
	validated, ok := rawClaims.(*validator.ValidatedClaims)
	if !ok || validated == nil {
		return IdentityClaims{}, errors.New("auth: unexpected claims type")
	}
	subject := validated.RegisteredClaims.Subject
	if strings.TrimSpace(subject) == "" || strings.ContainsRune(subject, '\x00') || utf8.RuneCountInString(subject) > MaxSubjectLen {
		return IdentityClaims{}, ErrMissingSubject
	}
	var email, displayName *string
	if custom, ok := validated.CustomClaims.(*customClaims); ok && custom != nil {
		email = NormalizeEmail(custom.Email)
		displayName = NormalizeDisplayName(custom.Name)
	}
	return IdentityClaims{
		Subject:     subject,
		Email:       email,
		DisplayName: displayName,
	}, nil
}

func classifyValidationError(err error) string {
	if errors.Is(err, ErrJWKSUnavailable) {
		return ReasonJWKSUnavailable
	}
	if errors.Is(err, ErrMissingSubject) {
		return ReasonMissingSubject
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, `"exp"`) || strings.Contains(msg, "expired"):
		return ReasonTokenExpired
	case strings.Contains(msg, `"aud"`) || strings.Contains(msg, "audience"):
		return ReasonInvalidAudience
	case strings.Contains(msg, `"iss"`) || strings.Contains(msg, "issuer"):
		return ReasonInvalidIssuer
	case strings.Contains(msg, "signature") || strings.Contains(msg, "verification"):
		return ReasonInvalidSignature
	default:
		return ReasonInvalidToken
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
