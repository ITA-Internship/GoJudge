package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/domain/user"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ user.Repository = (*UserRepository)(nil)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (r *UserRepository) ProvisionUser(ctx context.Context, in user.ProvisionInput) (user.User, error) {
	q := querier(ctx, r.pool)

	err := q.InsertUserIfNotExists(ctx, sqlcgen.InsertUserIfNotExistsParams{
		AuthSubject: in.AuthSubject,
		Email:       in.Email,
		DisplayName: in.DisplayName,
	})
	if err != nil {
		return user.User{}, fmt.Errorf("postgres: provision insert user: %w", err)
	}

	row, err := q.GetUserByAuthSubject(ctx, in.AuthSubject)
	if err != nil {
		return user.User{}, fmt.Errorf("postgres: provision select user: %w", err)
	}

	return user.User{
		ID:          row.ID,
		Email:       row.Email,
		DisplayName: row.DisplayName,
		Role:        row.Role,
	}, nil
}

func (r *UserRepository) RefreshProfile(ctx context.Context, id uuid.UUID, email, displayName *string) error {
	q := querier(ctx, r.pool)

	err := q.RefreshUserProfile(ctx, sqlcgen.RefreshUserProfileParams{
		ID:          id,
		Email:       email,
		DisplayName: displayName,
	})
	if err != nil {
		return fmt.Errorf("postgres: refresh user profile: %w", err)
	}
	return nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (user.User, error) {
	q := querier(ctx, r.pool)

	row, err := q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.User{}, user.ErrUserNotFound
		}
		return user.User{}, fmt.Errorf("postgres: get user by id: %w", err)
	}
	return user.User{
		ID:          row.ID,
		Email:       row.Email,
		DisplayName: row.DisplayName,
		Role:        row.Role,
	}, nil
}
