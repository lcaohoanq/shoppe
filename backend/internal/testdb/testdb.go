// Package testdb provides isolated PostgreSQL fixtures for HTTP tests.
package testdb

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lcaohoanq/shoppe/backend/internal/database"
)

// A new search path keeps migrations, fixtures and writes out of the developer's schema.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL or use make test to run PostgreSQL tests")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ToLower(rand.Text())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err = db.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if err = database.Migrate(ctx, db, Path(t, "internal/database/migrations")); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = database.Seed(ctx, db, Path(t, "seeds/catalog.sql")); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func Path(t *testing.T, rel string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test fixtures")
	}
	return filepath.Join(filepath.Dir(file), "../..", rel)
}
