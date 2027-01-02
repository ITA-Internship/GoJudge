//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// setupMigratedProblemsRepo gives each test its own migrated schema. All test
// schemas share one database, but no rows. Subtests of one test do share the
// schema, so they must clean the tables they use.
func setupMigratedProblemsRepo(t *testing.T) (*postgres.ProblemRepository, *pgxpool.Pool) {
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

	return postgres.NewProblemRepository(pool), pool
}

func TestProblemRepository_ListPublished(t *testing.T) {
	repo, pool := setupMigratedProblemsRepo(t)

	type seedRow struct {
		title      string
		difficulty int32
		status     string
	}

	tests := []struct {
		name       string
		seeds      []seedRow
		wantCount  int
		wantTitles map[string]int32
	}{
		{
			name:       "empty table returns empty non-nil slice",
			seeds:      nil,
			wantCount:  0,
			wantTitles: map[string]int32{},
		},
		{
			name: "only drafts returns empty slice",
			seeds: []seedRow{
				{title: "Hidden Draft 1", difficulty: 800, status: "draft"},
				{title: "Hidden Draft 2", difficulty: 1200, status: "draft"},
			},
			wantCount:  0,
			wantTitles: map[string]int32{},
		},
		{
			name: "filters out drafts and returns only published problems",
			seeds: []seedRow{
				{title: "Two Sum", difficulty: 800, status: "published"},
				{title: "Unfinished Task", difficulty: 1500, status: "draft"},
				{title: "HTTP Echo Server", difficulty: 1400, status: "published"},
			},
			wantCount: 2,
			wantTitles: map[string]int32{
				"Two Sum":          800,
				"HTTP Echo Server": 1400,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			if _, err := pool.Exec(ctx, `TRUNCATE TABLE submissions, problems CASCADE`); err != nil {
				t.Fatalf("truncate problems: %v", err)
			}

			for _, s := range tc.seeds {
				_, err := pool.Exec(ctx,
					`INSERT INTO problems (title, difficulty, status) VALUES ($1, $2, $3)`,
					s.title, s.difficulty, s.status,
				)
				if err != nil {
					t.Fatalf("seed problem %q: %v", s.title, err)
				}
			}

			got, err := repo.ListPublished(ctx, nil, 100)
			if err != nil {
				t.Fatalf("ListPublished failed: %v", err)
			}
			if got == nil {
				t.Fatal("expected non-nil slice, got nil")
			}
			if len(got) != tc.wantCount {
				t.Fatalf("got %d problems, want %d", len(got), tc.wantCount)
			}

			for _, p := range got {
				if p.ID == uuid.Nil {
					t.Errorf("expected non-nil UUID for problem %q", p.Title)
				}
				wantDiff, ok := tc.wantTitles[p.Title]
				if !ok {
					t.Errorf("unexpected problem returned: %+v", p)
					continue
				}
				if p.Difficulty != wantDiff {
					t.Errorf("problem %q difficulty = %d, want %d", p.Title, p.Difficulty, wantDiff)
				}
			}
		})
	}
}

func TestProblemsSchemaConstraints(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)

	tests := []struct {
		name       string
		title      string
		difficulty int32
		status     string
		wantErr    bool
	}{
		{
			name:       "valid problem with boundary values",
			title:      strings.Repeat("x", 120),
			difficulty: 3500,
			status:     "published",
			wantErr:    false,
		},
		{
			name:       "empty title rejected",
			title:      "",
			difficulty: 800,
			status:     "draft",
			wantErr:    true,
		},
		{
			name:       "title longer than 120 chars rejected",
			title:      strings.Repeat("x", 121),
			difficulty: 800,
			status:     "draft",
			wantErr:    true,
		},
		{
			name:       "difficulty below 800 rejected",
			title:      "Too Easy",
			difficulty: 799,
			status:     "draft",
			wantErr:    true,
		},
		{
			name:       "difficulty above 3500 rejected",
			title:      "Too Hard",
			difficulty: 3501,
			status:     "draft",
			wantErr:    true,
		},
		{
			name:       "invalid status rejected",
			title:      "Bad Status",
			difficulty: 1000,
			status:     "archived",
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			_, err := pool.Exec(ctx,
				`INSERT INTO problems (title, difficulty, status) VALUES ($1, $2, $3)`,
				tc.title, tc.difficulty, tc.status,
			)
			if tc.wantErr && err == nil {
				t.Errorf("expected constraint error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestProblemRepository_DatabaseFailurePropagation(t *testing.T) {
	dsn := testDatabaseDSN(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, postgres.Config{DSN: dsn})
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	repo := postgres.NewProblemRepository(pool)
	pool.Close()

	if _, err := repo.ListPublished(ctx, nil, 100); err == nil {
		t.Fatal("expected explicit error from ListPublished when DB is down, got nil")
	}
}
