package postgres

import (
	"context"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres/sqlcgen"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txKey struct{}

type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	t, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer func() { _ = t.Rollback(ctx) }()

	if err := fn(context.WithValue(ctx, txKey{}, t)); err != nil {
		return err
	}
	if err := t.Commit(ctx); err != nil {
		return fmt.Errorf("postgres: commit tx: %w", err)
	}
	return nil
}

func querier(ctx context.Context, pool *pgxpool.Pool) *sqlcgen.Queries {
	if t, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return sqlcgen.New(t)
	}
	return sqlcgen.New(pool)
}
