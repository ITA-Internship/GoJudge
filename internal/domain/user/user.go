package user

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type User struct {
	ID          uuid.UUID
	Email       *string
	DisplayName *string
	Role        string
}

type ProvisionInput struct {
	AuthSubject string
	Email       *string
	DisplayName *string
}
