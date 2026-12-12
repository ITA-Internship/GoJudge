package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var (
	ErrNoMigrations = errors.New("postgres: no migrations found")
)

func Migrate(ctx context.Context, dsn, dir, command string, out io.Writer) error {
	if dsn == "" {
		return ErrEmptyDSN
	}
	if dir == "" {
		return ErrNoMigrations
	}
	if out == nil {
		out = io.Discard
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("postgres: open migration db: %w", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("postgres: close migration db: %w", closeErr))
		}
	}()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS(dir))
	if err != nil {
		if errors.Is(err, goose.ErrNoMigrations) {
			return ErrNoMigrations
		}
		return fmt.Errorf("postgres: init goose provider: %w", err)
	}

	switch command {
	case "up":
		_, err = provider.Up(ctx)
	case "down":
		_, err = provider.Down(ctx)
	case "status":
		var statuses []*goose.MigrationStatus
		if statuses, err = provider.Status(ctx); err == nil {
			for _, s := range statuses {
				if _, err := fmt.Fprintf(out, "%-8s %s\n", s.State, s.Source.Path); err != nil {
					return fmt.Errorf("postgres: write migration status: %w", err)
				}
			}
		}
	default:
		return fmt.Errorf("postgres: unknown migrate command: %q", command)
	}
	if err != nil {
		return fmt.Errorf("postgres: migrate: %w", err)
	}
	return nil
}
