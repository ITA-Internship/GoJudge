package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

// Service orchestrates access-token validation and local user provisioning.
type Service struct {
	validator TokenValidator
	users     user.Repository
}

var _ Authenticator = (*Service)(nil)

// NewService creates an authentication application service backed by validator and users.
func NewService(validator TokenValidator, users user.Repository) (*Service, error) {
	if validator == nil {
		return nil, errors.New("auth: token validator is required")
	}
	if users == nil {
		return nil, errors.New("auth: user repository is required")
	}
	return &Service{
		validator: validator,
		users:     users,
	}, nil
}

// Authenticate validates rawToken and resolves or idempotently provisions the local user.
func (s *Service) Authenticate(ctx context.Context, rawToken string) (user.User, error) {
	claims, err := s.validator.ValidateToken(ctx, rawToken)
	if err != nil {
		return user.User{}, err
	}

	u, err := s.users.Provision(ctx, claims)
	if err != nil {
		return user.User{}, fmt.Errorf("%w: %w", ErrProvisioningUnavailable, err)
	}
	return u, nil
}
