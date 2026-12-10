package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

type stubValidator struct {
	calls   int
	lastTok string
	claims  user.IdentityClaims
	err     error
}

func (s *stubValidator) ValidateToken(_ context.Context, rawToken string) (user.IdentityClaims, error) {
	s.calls++
	s.lastTok = rawToken
	if s.err != nil {
		return user.IdentityClaims{}, s.err
	}
	return s.claims, nil
}

type stubUserRepository struct {
	calls      int
	lastClaims user.IdentityClaims
	user       user.User
	err        error
}

func (s *stubUserRepository) Provision(_ context.Context, claims user.IdentityClaims) (user.User, error) {
	s.calls++
	s.lastClaims = claims
	if s.err != nil {
		return user.User{}, s.err
	}
	return s.user, nil
}

func TestNewService_Errors(t *testing.T) {
	t.Run("nil validator", func(t *testing.T) {
		if _, err := NewService(nil, &stubUserRepository{}); err == nil {
			t.Fatal("expected error for nil validator, got nil")
		}
	})

	t.Run("nil repository", func(t *testing.T) {
		if _, err := NewService(&stubValidator{}, nil); err == nil {
			t.Fatal("expected error for nil repository, got nil")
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

		v := &stubValidator{claims: wantClaims}
		repo := &stubUserRepository{user: wantUser}
		svc, err := NewService(v, repo)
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
		if v.calls != 1 || v.lastTok != "token-value" {
			t.Fatalf("validator calls=%d lastTok=%q, want 1 and token-value", v.calls, v.lastTok)
		}
		if repo.calls != 1 || repo.lastClaims != wantClaims {
			t.Fatalf("repo calls=%d lastClaims=%+v, want 1 and %+v", repo.calls, repo.lastClaims, wantClaims)
		}
	})

	t.Run("validation failure skips repository", func(t *testing.T) {
		v := &stubValidator{err: ErrTokenExpired}
		repo := &stubUserRepository{}
		svc, err := NewService(v, repo)
		if err != nil {
			t.Fatalf("NewService: %v", err)
		}

		_, err = svc.Authenticate(context.Background(), "expired-token")
		if !errors.Is(err, ErrTokenExpired) {
			t.Fatalf("err = %v, want ErrTokenExpired", err)
		}
		if repo.calls != 0 {
			t.Fatalf("repository calls = %d, want 0", repo.calls)
		}
	})

	t.Run("JWKS unavailable propagates without provisioning", func(t *testing.T) {
		v := &stubValidator{err: ErrJWKSUnavailable}
		repo := &stubUserRepository{}
		svc, err := NewService(v, repo)
		if err != nil {
			t.Fatalf("NewService: %v", err)
		}

		_, err = svc.Authenticate(context.Background(), "token-value")
		if !errors.Is(err, ErrJWKSUnavailable) {
			t.Fatalf("err = %v, want ErrJWKSUnavailable", err)
		}
		if repo.calls != 0 {
			t.Fatalf("repository calls = %d, want 0", repo.calls)
		}
	})

	t.Run("repository error wraps ErrProvisioningUnavailable", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		v := &stubValidator{claims: user.IdentityClaims{Subject: "auth0|user-123"}}
		repo := &stubUserRepository{err: dbErr}
		svc, err := NewService(v, repo)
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
