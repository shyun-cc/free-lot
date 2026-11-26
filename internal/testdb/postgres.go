// Package testdb creates a disposable schema for PostgreSQL integration tests.
package testdb

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/shyun-cc/shw-gf-lib/migrate"

	"github.com/shyun-cc/free-lot/migrations"
)

func Open(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	dsn := os.Getenv("FREE_LOT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("FREE_LOT_TEST_DATABASE_URL is not set")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = admin.Close() })

	schema := fmt.Sprintf("free_lot_test_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	cfg.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = db.Close() })
	migrator, err := migrate.New(migrate.Config{
		FS: migrations.Files, Dialect: migrate.DialectPostgres,
		DB: func() (*sql.DB, error) { return db, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := migrator.Up(ctx); err != nil {
		t.Fatal(err)
	}
	return db
}
