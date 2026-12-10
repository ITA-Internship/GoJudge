//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/domain/user"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupMigratedUsersRepo(t *testing.T) (*postgres.UserRepository, *pgxpool.Pool) {
	t.Helper()

	adminPool := SetupTestPool(t)
	baseDSN := testDatabaseDSN(t)
	dsn := setupIsolatedSchema(t, adminPool, baseDSN)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	if err := postgres.Migrate(ctx, dsn, migrationsPath(t), "up", nil); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	pool, err := postgres.NewPool(ctx, postgres.Config{
		DSN:            dsn,
		MaxConns:       4,
		MinConns:       1,
		ConnectTimeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("initialize isolated test pool: %v", err)
	}
	t.Cleanup(pool.Close)

	return postgres.NewUserRepository(pool), pool
}

func TestUserRepository_ProvisionUser(t *testing.T) {
	repo, _ := setupMigratedUsersRepo(t)

	tests := []struct {
		name        string
		authSubject string
		email       *string
		displayName *string
		wantEmail   *string
		wantName    *string
		wantErr     bool
	}{
		{
			name:        "new user with full profile gets learner role",
			authSubject: "auth0|" + uuid.NewString(),
			email:       new("alice@example.com"),
			displayName: new("Alice"),
			wantEmail:   new("alice@example.com"),
			wantName:    new("Alice"),
		},
		{
			name:        "new user without optional claims stores nulls",
			authSubject: "auth0|" + uuid.NewString(),
			email:       nil,
			displayName: nil,
			wantEmail:   nil,
			wantName:    nil,
		},
		{
			name:        "two different subjects with same email succeed (D-3)",
			authSubject: "auth0|" + uuid.NewString(),
			email:       new("alice@example.com"),
			displayName: new("Alice Clone"),
			wantEmail:   new("alice@example.com"),
			wantName:    new("Alice Clone"),
		},
		{
			name:        "empty auth_subject violates check constraint",
			authSubject: "",
			email:       nil,
			displayName: nil,
			wantErr:     true,
		},
		{
			name:        "display_name exceeding 100 chars violates check constraint",
			authSubject: "auth0|" + uuid.NewString(),
			email:       nil,
			displayName: new(strings.Repeat("a", 101)),
			wantErr:     true,
		},
		{
			name:        "email exceeding 320 chars violates check constraint",
			authSubject: "auth0|" + uuid.NewString(),
			email:       new(strings.Repeat("a", 321)),
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			got, err := repo.ProvisionUser(ctx, user.ProvisionInput{
				AuthSubject: tc.authSubject,
				Email:       tc.email,
				DisplayName: tc.displayName,
			})
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (user=%+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.ID == uuid.Nil {
				t.Error("expected non-nil UUID")
			}
			if got.Role != "learner" {
				t.Errorf("got role %q, want %q", got.Role, "learner")
			}
			assertEqual(t, "email", got.Email, tc.wantEmail)
			assertEqual(t, "display_name", got.DisplayName, tc.wantName)

			again, err := repo.ProvisionUser(ctx, user.ProvisionInput{
				AuthSubject: tc.authSubject,
				Email:       new("ignored@example.com"),
				DisplayName: new("Ignored"),
			})
			if err != nil {
				t.Fatalf("repeat provision failed: %v", err)
			}
			if again.ID != got.ID {
				t.Errorf("repeat provision returned different ID: got %v, want %v", again.ID, got.ID)
			}
		})
	}
}

func TestUserRepository_RefreshProfile(t *testing.T) {
	repo, pool := setupMigratedUsersRepo(t)

	tests := []struct {
		name          string
		initialEmail  *string
		initialName   *string
		updateEmail   *string
		updateName    *string
		wantEmail     *string
		wantName      *string
		wantTouchTime bool
	}{
		{
			name:          "nil claims preserve stored values and skip updated_at",
			initialEmail:  new("init@example.com"),
			initialName:   new("Init Name"),
			updateEmail:   nil,
			updateName:    nil,
			wantEmail:     new("init@example.com"),
			wantName:      new("Init Name"),
			wantTouchTime: false,
		},
		{
			name:          "identical values skip updated_at",
			initialEmail:  new("same@example.com"),
			initialName:   new("Same Name"),
			updateEmail:   new("same@example.com"),
			updateName:    new("Same Name"),
			wantEmail:     new("same@example.com"),
			wantName:      new("Same Name"),
			wantTouchTime: false,
		},
		{
			name:          "partial update refreshes only non-nil changed field",
			initialEmail:  new("keep@example.com"),
			initialName:   new("Old Name"),
			updateEmail:   nil,
			updateName:    new("New Name"),
			wantEmail:     new("keep@example.com"),
			wantName:      new("New Name"),
			wantTouchTime: true,
		},
		{
			name:          "populates previously null fields",
			initialEmail:  nil,
			initialName:   nil,
			updateEmail:   new("added@example.com"),
			updateName:    new("Added Name"),
			wantEmail:     new("added@example.com"),
			wantName:      new("Added Name"),
			wantTouchTime: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			created, err := repo.ProvisionUser(ctx, user.ProvisionInput{
				AuthSubject: "auth0|" + uuid.NewString(),
				Email:       tc.initialEmail,
				DisplayName: tc.initialName,
			})
			if err != nil {
				t.Fatalf("provision failed: %v", err)
			}

			var beforeUpdatedAt time.Time
			if err := pool.QueryRow(ctx, `SELECT updated_at FROM users WHERE id = $1`, created.ID).Scan(&beforeUpdatedAt); err != nil {
				t.Fatalf("select updated_at before: %v", err)
			}

			time.Sleep(5 * time.Millisecond)

			if err := repo.RefreshProfile(ctx, created.ID, tc.updateEmail, tc.updateName); err != nil {
				t.Fatalf("refresh profile failed: %v", err)
			}

			got, err := repo.GetUserByID(ctx, created.ID)
			if err != nil {
				t.Fatalf("get by id failed: %v", err)
			}
			assertEqual(t, "email", got.Email, tc.wantEmail)
			assertEqual(t, "display_name", got.DisplayName, tc.wantName)

			var afterUpdatedAt time.Time
			if err := pool.QueryRow(ctx, `SELECT updated_at FROM users WHERE id = $1`, created.ID).Scan(&afterUpdatedAt); err != nil {
				t.Fatalf("select updated_at after: %v", err)
			}

			touched := !afterUpdatedAt.Equal(beforeUpdatedAt)
			if touched != tc.wantTouchTime {
				t.Errorf("updated_at changed = %v, want %v (before=%v, after=%v)", touched, tc.wantTouchTime, beforeUpdatedAt, afterUpdatedAt)
			}
		})
	}
}

func TestUserRepository_GetUserByID(t *testing.T) {

	repo, _ := setupMigratedUsersRepo(t)
	setupCtx, setupCancel := context.WithTimeout(t.Context(), 5*time.Second)
	existing, err := repo.ProvisionUser(setupCtx, user.ProvisionInput{
		AuthSubject: "auth0|" + uuid.NewString(),
		Email:       new("u@example.com"),
		DisplayName: new("User"),
	})
	setupCancel()

	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	tests := []struct {
		name    string
		id      uuid.UUID
		want    user.User
		wantErr error
	}{
		{
			name: "existing user returns profile",
			id:   existing.ID,
			want: existing,
		},
		{
			name:    "unknown uuid returns ErrUserNotFound",
			id:      uuid.New(),
			wantErr: user.ErrUserNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			got, err := repo.GetUserByID(ctx, tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			if got.ID != tc.want.ID || got.Role != tc.want.Role {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			assertEqual(t, "email", got.Email, tc.want.Email)
			assertEqual(t, "display_name", got.DisplayName, tc.want.DisplayName)
		})
	}
}

func TestUserRepository_ProvisionUser_ConcurrentIdempotency(t *testing.T) {
	repo, _ := setupMigratedUsersRepo(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	sub := "auth0|concurrent-" + uuid.NewString()
	const workers = 12

	var wg sync.WaitGroup
	results := make([]user.User, workers)
	errs := make([]error, workers)

	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			results[idx], errs[idx] = repo.ProvisionUser(ctx, user.ProvisionInput{
				AuthSubject: sub,
				Email:       new("race@example.com"),
				DisplayName: new("Racer"),
			})
		}(i)
	}
	close(start)
	wg.Wait()

	firstID := results[0].ID
	if firstID == uuid.Nil {
		t.Fatal("expected non-nil UUID")
	}
	for i := range workers {
		if errs[i] != nil {
			t.Fatalf("worker %d error: %v", i, errs[i])
		}
		if results[i].ID != firstID {
			t.Fatalf("worker %d ID mismatch: got %v, want %v", i, results[i].ID, firstID)
		}
	}
}

func TestUserRepository_DatabaseFailurePropagation(t *testing.T) {
	dsn := testDatabaseDSN(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, postgres.Config{DSN: dsn})
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	repo := postgres.NewUserRepository(pool)
	pool.Close()

	tests := []struct {
		name string
		call func(context.Context) error
	}{
		{
			name: "ProvisionUser propagates DB failure",
			call: func(ctx context.Context) error {
				_, err := repo.ProvisionUser(ctx, user.ProvisionInput{
					AuthSubject: "auth0|down",
					Email:       nil,
					DisplayName: nil,
				})
				return err
			},
		},
		{
			name: "RefreshProfile propagates DB failure",
			call: func(ctx context.Context) error {
				return repo.RefreshProfile(ctx, uuid.New(), new("a@b.c"), nil)
			},
		},
		{
			name: "GetUserByID propagates DB failure",
			call: func(ctx context.Context) error {
				_, err := repo.GetUserByID(ctx, uuid.New())
				return err
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(ctx); err == nil {
				t.Fatal("expected explicit DB error, got nil")
			}
		})
	}
}

func assertEqual(t *testing.T, field string, got, want *string) {
	t.Helper()
	switch {
	case got == nil && want == nil:
		return
	case got == nil || want == nil:
		t.Errorf("%s mismatch: got %v, want %v", field, got, want)
	case *got != *want:
		t.Errorf("%s mismatch: got %q, want %q", field, *got, *want)
	}
}
