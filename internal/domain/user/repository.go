package user

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	ProvisionUser(ctx context.Context, in ProvisionInput) (User, error)
	RefreshProfile(ctx context.Context, id uuid.UUID, email, displayName *string) error
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
}
