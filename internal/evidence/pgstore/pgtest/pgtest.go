// Package pgtest — изолированная тестовая схема PostgreSQL для интеграционных
// тестов. DSN только из CPS_TEST_PG_DSN; без него тесты честно skipped.
package pgtest

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oklog/ulid/v2"

	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
)

func Setup(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("CPS_TEST_PG_DSN")
	if dsn == "" {
		t.Skip("CPS_TEST_PG_DSN not set: no PostgreSQL stand (not_run)")
	}
	schema := "test_" + ulid.Make().String()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse DSN: %v", err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET search_path TO "+schema)
		return err
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		t.Fatalf("create schema: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
		t.Fatalf("pool: %v", err)
	}
	if err := pgstore.Migrate(ctx, pool); err != nil {
		pool.Close()
		admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	return pool
}
