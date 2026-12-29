package auth

import "errors"

var (
	// ErrTokenExpired indicates that the access token has passed its expiry time.
	ErrTokenExpired = errors.New("auth: token expired")
	// ErrInvalidSignature indicates that the token signature could not be verified.
	ErrInvalidSignature = errors.New("auth: invalid token signature")
	// ErrInvalidIssuer indicates that the token issuer does not match the configured issuer.
	ErrInvalidIssuer = errors.New("auth: invalid token issuer")
	// ErrInvalidAudience indicates that the token audience does not include the configured audience.
	ErrInvalidAudience = errors.New("auth: invalid token audience")
	// ErrMissingSubject indicates that a validated token has no usable subject claim.
	ErrMissingSubject = errors.New("auth: token subject is missing or invalid")
	// ErrInvalidToken indicates that the token is malformed or failed validation.
	ErrInvalidToken = errors.New("auth: invalid token")
	// ErrJWKSUnavailable indicates that signing keys cannot be fetched and no usable cached key exists.
	ErrJWKSUnavailable = errors.New("auth: signing keys unavailable")
	// ErrProvisioningUnavailable indicates that the local user record could not be loaded or provisioned.
	ErrProvisioningUnavailable = errors.New("auth: user provisioning unavailable")
)
