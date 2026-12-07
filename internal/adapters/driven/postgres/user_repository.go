package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound = errors.New("postgres: user not found")
)

type UserProfile struct {
	ID          uuid.UUID
	Email       *string
	DisplayName *string
	Role        string
}

type UserRepository struct {
	q *sqlcgen.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		q: sqlcgen.New(pool),
	}
}

func (r *UserRepository) ProvisionUser(ctx context.Context, authSubject string, email, displayName *string) (UserProfile, error) {
	err := r.q.InsertUserIfNotExists(ctx, sqlcgen.InsertUserIfNotExistsParams{
		AuthSubject: authSubject,
		Email:       email,
		DisplayName: displayName,
	})
	if err != nil {
		return UserProfile{}, fmt.Errorf("postgres: provision insert user: %w", err)
	}

	row, err := r.q.GetUserByAuthSubject(ctx, authSubject)
	if err != nil {
		return UserProfile{}, fmt.Errorf("postgres: provision select user: %w", err)
	}

	return UserProfile{
		ID:          row.ID,
		Email:       row.Email,
		DisplayName: row.DisplayName,
		Role:        row.Role,
	}, nil
}

func (r *UserRepository) RefreshProfile(ctx context.Context, id uuid.UUID, email, displayName *string) error {
	err := r.q.RefreshUserProfile(ctx, sqlcgen.RefreshUserProfileParams{
		ID:          id,
		Email:       email,
		DisplayName: displayName,
	})
	if err != nil {
		return fmt.Errorf("postgres: refresh user profile: %w", err)
	}
	return nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (UserProfile, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserProfile{}, ErrUserNotFound
		}
		return UserProfile{}, fmt.Errorf("postgres: get user by id: %w", err)
	}
	return UserProfile{
		ID:          row.ID,
		Email:       row.Email,
		DisplayName: row.DisplayName,
		Role:        row.Role,
	}, nil
}
