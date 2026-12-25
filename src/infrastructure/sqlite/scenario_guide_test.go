package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

func TestScenarioGuideMigrationPreservesExistingRun(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "before-guide.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:2] {
		if _, err := db.ExecContext(ctx, m.sql); err != nil {
			t.Fatal(err)
		}
	}
	store := NewStore(db)
	now := time.Date(2026, 12, 21, 1, 0, 0, 0, time.UTC)
	userID, err := store.CreateUser(ctx, ports.NewUserRecord{Username: "learner", Role: ports.RoleUser}, now)
	if err != nil {
		t.Fatal(err)
	}
	const id = "existing-lab"
	const contentID = "ub-01-disk-full"
	if err := store.InsertLabSession(ctx, session.Session{ID: id, UserID: userID, Mode: session.ModeScenario, RuntimeType: "incus",
		InstanceName: id, Status: session.StatusRunning, CurrentContentID: contentID, CreatedAt: now, LastActiveAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO scenario_runs (session_id, content_id, started_at, max_hint_level, verified_at) VALUES (?, ?, ?, 2, ?)`,
		id, contentID, ts(now), ts(now)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, migrations[2].sql); err != nil {
		t.Fatal(err)
	}
	run, err := store.ScenarioRun(ctx, id)
	if err != nil || run.Mode != "normal" || run.GuideStep != 0 || run.GuideGeneration != 0 || run.MaxHintLevel != 2 || run.VerifiedAt == nil || !run.VerifiedAt.Equal(now) {
		t.Fatalf("legacy scenario run after migration: %+v, %v", run, err)
	}
}
