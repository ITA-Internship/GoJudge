package auth

import (
	"context"

	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

type userContextKey struct{}

// WithUser returns a child context carrying the authenticated local user.
func WithUser(ctx context.Context, u user.User) context.Context {
	return context.WithValue(ctx, userContextKey{}, u)
}

// UserFromContext returns the authenticated user stored in ctx, if present.
func UserFromContext(ctx context.Context) (user.User, bool) {
	if ctx == nil {
		return user.User{}, false
	}
	u, ok := ctx.Value(userContextKey{}).(user.User)
	return u, ok
}
