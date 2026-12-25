package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"

	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

func TestNewService_Errors(t *testing.T) {
	t.Run("nil validator", func(t *testing.T) {
		if _, err := NewService(nil, NewMockProvisioner(t)); err == nil {
			t.Fatal("expected error for nil validator, got nil")
		}
	})

	t.Run("nil provisioner", func(t *testing.T) {
		if _, err := NewService(NewMockTokenValidator(t), nil); err == nil {
			t.Fatal("expected error for nil provisioner, got nil")
		}
	})
}

func TestService_Authenticate(t *testing.T) {
	email := "learner@example.com"
	name := "Jane Learner"

	t.Run("valid token provisions and returns user", func(t *testing.T) {
		wantClaims := user.IdentityClaims{
			Subject:     "auth0|user-123",
			Email:       &email,
			DisplayName: &name,
		}
		wantUser := user.User{
			ID:          "6f1c0a52-3c8e-4d7b-9a51-1f2d3e4a5b6c",
			Email:       &email,
			DisplayName: &name,
			Role:        user.RoleLearner,
		}

		v := NewMockTokenValidator(t)
		v.EXPECT().ValidateToken(mock.Anything, "token-value").Return(wantClaims, nil).Once()
		prov := NewMockProvisioner(t)
		prov.EXPECT().Provision(mock.Anything, wantClaims).Return(wantUser, nil).Once()

		svc, err := NewService(v, prov)
		if err != nil {
			t.Fatalf("NewService: %v", err)
		}

		got, err := svc.Authenticate(context.Background(), "token-value")
		if err != nil {
			t.Fatalf("Authenticate() error = %v, want nil", err)
		}
		if got != wantUser {
			t.Fatalf("Authenticate() = %+v, want %+v", got, wantUser)
		}
	})

	t.Run("validation failure skips provisioner", func(t *testing.T) {
		v := NewMockTokenValidator(t)
		v.EXPECT().ValidateToken(mock.Anything, "expired-token").Return(user.IdentityClaims{}, ErrTokenExpired).Once()
		prov := NewMockProvisioner(t)

		svc, err := NewService(v, prov)
		if err != nil {
			t.Fatalf("NewService: %v", err)
		}

		_, err = svc.Authenticate(context.Background(), "expired-token")
		if !errors.Is(err, ErrTokenExpired) {
			t.Fatalf("err = %v, want ErrTokenExpired", err)
		}
	})

	t.Run("JWKS unavailable propagates without provisioning", func(t *testing.T) {
		v := NewMockTokenValidator(t)
		v.EXPECT().ValidateToken(mock.Anything, "token-value").Return(user.IdentityClaims{}, ErrJWKSUnavailable).Once()
		prov := NewMockProvisioner(t)

		svc, err := NewService(v, prov)
		if err != nil {
			t.Fatalf("NewService: %v", err)
		}

		_, err = svc.Authenticate(context.Background(), "token-value")
		if !errors.Is(err, ErrJWKSUnavailable) {
			t.Fatalf("err = %v, want ErrJWKSUnavailable", err)
		}
	})

	t.Run("provisioner error wraps ErrProvisioningUnavailable", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		claims := user.IdentityClaims{Subject: "auth0|user-123"}

		v := NewMockTokenValidator(t)
		v.EXPECT().ValidateToken(mock.Anything, "token-value").Return(claims, nil).Once()
		prov := NewMockProvisioner(t)
		prov.EXPECT().Provision(mock.Anything, claims).Return(user.User{}, dbErr).Once()

		svc, err := NewService(v, prov)
		if err != nil {
			t.Fatalf("NewService: %v", err)
		}

		_, err = svc.Authenticate(context.Background(), "token-value")
		if !errors.Is(err, ErrProvisioningUnavailable) {
			t.Fatalf("err = %v, want ErrProvisioningUnavailable", err)
		}
		if !errors.Is(err, dbErr) {
			t.Fatalf("err = %v, want wrapped dbErr", err)
		}
	})
}
