package auth

import (
	"context"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

func TestUserContext(t *testing.T) {
	t.Run("returns stored user", func(t *testing.T) {
		email := "learner@example.com"
		name := "Learner"
		want := user.User{
			ID:          "user-1",
			Email:       &email,
			DisplayName: &name,
			Role:        user.RoleLearner,
		}

		ctx := WithUser(context.Background(), want)

		got, ok := UserFromContext(ctx)
		if !ok {
			t.Fatal("expected user in context, got ok=false")
		}
		if got.ID != want.ID {
			t.Fatalf("ID = %q, want %q", got.ID, want.ID)
		}
		if got.Role != want.Role {
			t.Fatalf("Role = %q, want %q", got.Role, want.Role)
		}
		if got.Email == nil || *got.Email != email {
			t.Fatalf("Email = %v, want %q", got.Email, email)
		}
		if got.DisplayName == nil || *got.DisplayName != name {
			t.Fatalf("DisplayName = %v, want %q", got.DisplayName, name)
		}
	})

	t.Run("missing user", func(t *testing.T) {
		got, ok := UserFromContext(context.Background())
		if ok {
			t.Fatalf("expected ok=false, got true with user %+v", got)
		}
		if got != (user.User{}) {
			t.Fatalf("expected zero User, got %+v", got)
		}
	})

	t.Run("nil context", func(t *testing.T) {
		var ctx context.Context

		got, ok := UserFromContext(ctx)
		if ok {
			t.Fatalf("expected ok=false, got true with user %+v", got)
		}
		if got != (user.User{}) {
			t.Fatalf("expected zero User, got %+v", got)
		}
	})
}
