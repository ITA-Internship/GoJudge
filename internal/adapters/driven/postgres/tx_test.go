//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/domain/user"
	"github.com/google/uuid"
)

func TestTxManager_WithinTx(t *testing.T) {
	repo, pool := setupMigratedUsersRepo(t)
	m := postgres.NewTxManager(pool)
	errBoom := errors.New("boom")

	email := "alice@example.com"
	displayName := "tx test"

	provision := func(ctx context.Context, repo *postgres.UserRepository, ids *[]uuid.UUID) error {
		u, err := repo.ProvisionUser(ctx, user.ProvisionInput{
			AuthSubject: "tx-test-" + uuid.NewString(),
			Email:       &email,
			DisplayName: &displayName,
		})
		if err != nil {
			return err
		}
		*ids = append(*ids, u.ID)
		return nil
	}

	tests := []struct {
		name          string
		run           func(ctx context.Context, m *postgres.TxManager, repo *postgres.UserRepository, ids *[]uuid.UUID) error
		wantErr       error
		wantPersisted bool
	}{
		{
			name: "commit persists all writes",
			run: func(ctx context.Context, m *postgres.TxManager, repo *postgres.UserRepository, ids *[]uuid.UUID) error {
				return m.WithinTx(ctx, func(ctx context.Context) error {
					if err := provision(ctx, repo, ids); err != nil {
						return err
					}
					return provision(ctx, repo, ids)
				})
			},
			wantPersisted: true,
		},
		{
			name: "error rolls back all writes",
			run: func(ctx context.Context, m *postgres.TxManager, repo *postgres.UserRepository, ids *[]uuid.UUID) error {
				return m.WithinTx(ctx, func(ctx context.Context) error {
					if err := provision(ctx, repo, ids); err != nil {
						return err
					}
					return errBoom
				})
			},
			wantErr:       errBoom,
			wantPersisted: false,
		},
		{
			name: "nested call joins outer tx and commits with it",
			run: func(ctx context.Context, m *postgres.TxManager, repo *postgres.UserRepository, ids *[]uuid.UUID) error {
				return m.WithinTx(ctx, func(ctx context.Context) error {
					if err := m.WithinTx(ctx, func(ctx context.Context) error {
						return provision(ctx, repo, ids)
					}); err != nil {
						return err
					}
					return provision(ctx, repo, ids)
				})
			},
			wantPersisted: true,
		},
		{
			name: "nested call rolls back when outer fails",
			run: func(ctx context.Context, m *postgres.TxManager, repo *postgres.UserRepository, ids *[]uuid.UUID) error {
				return m.WithinTx(ctx, func(ctx context.Context) error {
					if err := m.WithinTx(ctx, func(ctx context.Context) error {
						return provision(ctx, repo, ids)
					}); err != nil {
						return err
					}
					return errBoom
				})
			},
			wantErr:       errBoom,
			wantPersisted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ids []uuid.UUID
			t.Cleanup(func() {
				for _, id := range ids {
					_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, id)
				}
			})

			err := tt.run(t.Context(), m, repo, &ids)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if len(ids) == 0 {
				t.Fatal("test bug: no users were provisioned")
			}

			for _, id := range ids {
				_, err := repo.GetUserByID(t.Context(), id)
				switch {
				case tt.wantPersisted && err != nil:
					t.Fatalf("user %s should be persisted, got %v", id, err)
				case !tt.wantPersisted && !errors.Is(err, user.ErrUserNotFound):
					t.Fatalf("user %s should be rolled back, got %v", id, err)
				}
			}
		})
	}
}
