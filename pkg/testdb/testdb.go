// Package testdb provides helpers for integration tests against the test database.
//
// Database connection is loaded from config/app.test.yaml (relative to the
// repo root), so there is no need to set environment variables.
// Tests are skipped automatically if the test database is unreachable.
package testdb

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	_ "github.com/lib/pq"
	"github.com/meowmove/backend/internal/config"
)

// testConfigPath returns the absolute path to config/app.test.yaml,
// regardless of which package is running the test.
func testConfigPath() string {
	// __file__ of this source file: pkg/testdb/testdb.go
	// repo root is two directories up
	_, thisFile, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(thisFile), "..", "..")
	return filepath.Join(root, "config", "app.test.yaml")
}

// Open connects to the test database defined in config/app.test.yaml.
// The connection is closed automatically when the test ends.
// The test is skipped (not failed) if the database is unreachable.
func Open(t *testing.T) *sql.DB {
	t.Helper()

	cfg, err := config.Load(testConfigPath())
	if err != nil {
		t.Skipf("testdb: cannot load config/app.test.yaml: %v", err)
	}

	db, err := sql.Open("postgres", cfg.Database.DSN())
	if err != nil {
		t.Skipf("testdb: open failed: %v", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Skipf("testdb: ping failed (%v) — is meowmove_test DB running?", err)
	}

	t.Cleanup(func() { db.Close() })
	return db
}

// Truncate removes all rows from the given tables using CASCADE.
// Call in t.Cleanup to keep each test isolated.
func Truncate(t *testing.T, db *sql.DB, tables ...string) {
	t.Helper()
	for _, tbl := range tables {
		if _, err := db.Exec(fmt.Sprintf("TRUNCATE %s CASCADE", tbl)); err != nil {
			t.Fatalf("testdb: truncate %s: %v", tbl, err)
		}
	}
}

// SeedUser inserts a unique test user and returns its UUID.
func SeedUser(t *testing.T, db *sql.DB) string {
	t.Helper()
	var id string
	err := db.QueryRow(`
		INSERT INTO users (auth_provider, provider_uid, display_name)
		VALUES ('phone', '+86_test_' || gen_random_uuid()::text, 'Test User')
		RETURNING id`,
	).Scan(&id)
	if err != nil {
		t.Fatalf("testdb: seed user: %v", err)
	}
	return id
}

// SeedCurrency ensures the fish_treat currency row exists.
func SeedCurrency(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`
		INSERT INTO currencies (key, display_name)
		VALUES ('fish_treat', '小鱼干')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("testdb: seed currency: %v", err)
	}
}

// FirstTaskTemplate returns the id and reward of the first active task template.
// Skips the test if no templates are seeded (run make migrate-test first).
func FirstTaskTemplate(t *testing.T, db *sql.DB) (id string, reward int) {
	t.Helper()
	err := db.QueryRow(
		`SELECT id, reward FROM task_templates WHERE active=TRUE ORDER BY sort_order LIMIT 1`,
	).Scan(&id, &reward)
	if err != nil {
		t.Skipf("testdb: no task templates — run 'make migrate-test' to seed: %v", err)
	}
	return id, reward
}
