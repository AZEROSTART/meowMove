package task

import (
	"context"
	"testing"
	"time"

	"github.com/meowmove/backend/pkg/testdb"
)

// Integration tests run against the real test database (config/app.test.yaml → meowmove_test).
// Skipped when running with -short flag or when the test DB is unreachable.
// Run: make test-integration  (or make migrate-test first if DB is not seeded)

func TestIntegration_Repository_Complete_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	db := testdb.Open(t)
	userID := testdb.SeedUser(t, db)
	tmplID, _ := testdb.FirstTaskTemplate(t, db)
	t.Cleanup(func() { testdb.Truncate(t, db, "task_completions") })

	repo := NewRepository(db)
	today := time.Now().UTC().Truncate(24 * time.Hour)

	completedAt, err := repo.Complete(context.Background(), userID, tmplID, today)
	if err != nil {
		t.Fatalf("Complete: unexpected error: %v", err)
	}
	if completedAt.IsZero() {
		t.Error("expected non-zero completedAt")
	}
}

func TestIntegration_Repository_Complete_AlreadyCompleted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	db := testdb.Open(t)
	userID := testdb.SeedUser(t, db)
	tmplID, _ := testdb.FirstTaskTemplate(t, db)
	t.Cleanup(func() { testdb.Truncate(t, db, "task_completions") })

	repo := NewRepository(db)
	today := time.Now().UTC().Truncate(24 * time.Hour)

	if _, err := repo.Complete(context.Background(), userID, tmplID, today); err != nil {
		t.Fatalf("first Complete: %v", err)
	}

	_, err := repo.Complete(context.Background(), userID, tmplID, today)
	if err != ErrAlreadyCompleted {
		t.Errorf("second Complete: expected ErrAlreadyCompleted, got: %v", err)
	}
}

func TestIntegration_Repository_ListWithStatus_BeforeAndAfterComplete(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	db := testdb.Open(t)
	userID := testdb.SeedUser(t, db)
	tmplID, _ := testdb.FirstTaskTemplate(t, db)
	t.Cleanup(func() { testdb.Truncate(t, db, "task_completions") })

	repo := NewRepository(db)
	today := time.Now().UTC().Truncate(24 * time.Hour)

	// Before completing: all tasks should be incomplete
	tasks, err := repo.ListWithStatus(context.Background(), userID, today)
	if err != nil {
		t.Fatalf("ListWithStatus: %v", err)
	}
	if len(tasks) == 0 {
		t.Fatal("expected at least one task template")
	}
	for _, tk := range tasks {
		if tk.IsCompleted {
			t.Errorf("task %q should not be completed before Complete()", tk.Key)
		}
	}

	// Complete the first task
	if _, err := repo.Complete(context.Background(), userID, tmplID, today); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	// After completing: the target task should be marked completed
	tasks, err = repo.ListWithStatus(context.Background(), userID, today)
	if err != nil {
		t.Fatalf("ListWithStatus after complete: %v", err)
	}
	found := false
	for _, tk := range tasks {
		if tk.ID == tmplID {
			found = true
			if !tk.IsCompleted {
				t.Errorf("task %q should be completed", tk.Key)
			}
			if tk.CompletedAt == nil {
				t.Errorf("task %q CompletedAt should not be nil", tk.Key)
			}
		}
	}
	if !found {
		t.Errorf("task template %q not found in list", tmplID)
	}
}

func TestIntegration_Repository_Complete_DifferentDays_Allowed(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	db := testdb.Open(t)
	userID := testdb.SeedUser(t, db)
	tmplID, _ := testdb.FirstTaskTemplate(t, db)
	t.Cleanup(func() { testdb.Truncate(t, db, "task_completions") })

	repo := NewRepository(db)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	yesterday := today.AddDate(0, 0, -1)

	if _, err := repo.Complete(context.Background(), userID, tmplID, yesterday); err != nil {
		t.Fatalf("Complete yesterday: %v", err)
	}
	// Same task on a different day should succeed
	if _, err := repo.Complete(context.Background(), userID, tmplID, today); err != nil {
		t.Errorf("Complete today (different day): expected success, got: %v", err)
	}
}
