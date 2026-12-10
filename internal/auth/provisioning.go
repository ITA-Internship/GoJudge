package auth

import (
	"context"
	"fmt"
)

// UserRepository is the data access that provisioning needs (CON-05 U-1, U-2).
// It is defined here so auth does not import the postgres adapter; a thin
// adapter over the INF-05 repository satisfies it.
type UserRepository interface {
	// ProvisionUser inserts the user if absent and
	// always returns the single stored row for the subject.
	ProvisionUser(ctx context.Context, subject string, email, displayName *string) (User, error)
	// RefreshProfile updates email/display_name; nil keeps the stored value.
	RefreshProfile(ctx context.Context, id string, email, displayName *string) error
}

type userProvisioning struct {
	repo UserRepository
}

// NewUserProvisioner returns a UserProvisioner backed by repo.
func NewUserProvisioner(repo UserRepository) UserProvisioner {
	return &userProvisioning{repo: repo}
}

// Provision returns the local user for the validated identity, creating it on
// the first request. Idempotency for concurrent first requests is provided by
// the repository (INSERT ... ON CONFLICT DO NOTHING, then SELECT).
func (u *userProvisioning) Provision(ctx context.Context, claims IdentityClaims) (User, error) {
	user, err := u.repo.ProvisionUser(ctx, claims.Subject, claims.Email, claims.DisplayName)
	if err != nil {
		return User{}, fmt.Errorf("auth: provision user: %w", err)
	}

	// The repository skips the write when nothing changed.
	if hasChanged(claims.Email, user.Email) || hasChanged(claims.DisplayName, user.DisplayName) {
		// A claim without a usable value never clears a stored one:
		// fall back to the stored value, so we pass real values for both fields and
		// do not depend on how the repository treats nil.
		user.Email = keepStored(claims.Email, user.Email)
		user.DisplayName = keepStored(claims.DisplayName, user.DisplayName)

		if err := u.repo.RefreshProfile(ctx, user.ID, user.Email, user.DisplayName); err != nil {
			return User{}, fmt.Errorf("auth: refresh user profile: %w", err)
		}
	}

	return user, nil
}

// keepStored returns the claim when it has a value, otherwise the stored value.
func keepStored(claim, stored *string) *string {
	if claim != nil {
		return claim
	}
	return stored
}

func hasChanged(claim, stored *string) bool {
	if claim == nil {
		return false
	}
	return stored == nil || *claim != *stored
}
