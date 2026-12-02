package auth

import (
	"context"
	"testing"
)

func TestUserContext(t *testing.T) {
	t.Run("returns stored user", func(t *testing.T) {
		want := User{
			ID:          "user-1",
			Email:       strPtr("learner@example.com"),
			DisplayName: strPtr("Learner"),
			Role:        RoleLearner,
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
		assertStringPtr(t, got.Email, want.Email)
		assertStringPtr(t, got.DisplayName, want.DisplayName)
	})

	t.Run("missing user", func(t *testing.T) {
		got, ok := UserFromContext(context.Background())
		if ok {
			t.Fatalf("expected ok=false, got true with user %+v", got)
		}
		if got != (User{}) {
			t.Fatalf("expected zero User, got %+v", got)
		}
	})

	t.Run("nil context", func(t *testing.T) {
		var ctx context.Context

		got, ok := UserFromContext(ctx)
		if ok {
			t.Fatalf("expected ok=false, got true with user %+v", got)
		}
		if got != (User{}) {
			t.Fatalf("expected zero User, got %+v", got)
		}
	})
}
