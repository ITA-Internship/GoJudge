// Package userbridge adapts the repository's user model (domain/user) to the
// port used by provisioning (core/user).
//
// TEMPORARY: it only exists while the two user models are separate. Delete the
// package and wire the repository directly once they are unified.
package userbridge

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	coreuser "github.com/ITA-Internship/GoJudge/internal/core/user"
	domainuser "github.com/ITA-Internship/GoJudge/internal/domain/user"
)

// Bridge implements coreuser.UserRepository on top of domainuser.Repository.
// It only converts types and contains no logic.
type Bridge struct {
	repo domainuser.Repository
}

var _ coreuser.UserRepository = (*Bridge)(nil)

// New returns a Bridge backed by repo.
func New(repo domainuser.Repository) *Bridge {
	return &Bridge{repo: repo}
}

// ProvisionUser maps the arguments to ProvisionInput and the result to the core user.
func (b *Bridge) ProvisionUser(ctx context.Context, subject string, email, displayName *string) (coreuser.User, error) {
	u, err := b.repo.ProvisionUser(ctx, domainuser.ProvisionInput{
		AuthSubject: subject,
		Email:       email,
		DisplayName: displayName,
	})
	if err != nil {
		return coreuser.User{}, err
	}
	return toCore(u), nil
}

// RefreshProfile parses the string ID into a UUID and forwards the call.
func (b *Bridge) RefreshProfile(ctx context.Context, id string, email, displayName *string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("userbridge: invalid user id: %w", err)
	}
	return b.repo.RefreshProfile(ctx, uid, email, displayName)
}

func toCore(u domainuser.User) coreuser.User {
	return coreuser.User{
		ID:          u.ID.String(),
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        coreuser.Role(u.Role),
	}
}
