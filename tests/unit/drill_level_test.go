package unit_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/srs"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
	"github.com/watawatan1984/linux-gym/src/infrastructure/sqlite"
)

func itemLevels(t *testing.T, e *env, sessionID string) map[content.Level]int {
	t.Helper()
	items, err := e.store.DrillItems(context.Background(), sessionID)
	if err != nil {
		t.Fatal(err)
	}
	cat, out := testCatalog(), map[content.Level]int{}
	for _, it := range items {
		out[cat.Drills[it.ContentID].Level()]++
	}
	return out
}

func TestDrillSetHoldsOnlyTheChosenClass(t *testing.T) {
	// The test catalog has 12 beginner, 4 intermediate and 2 advanced drills.
	for level, want := range map[content.Level]int{content.LevelBeginner: 10, content.LevelIntermediate: 4, content.LevelAdvanced: 2} {
		t.Run(string(level), func(t *testing.T) {
			e, ctx := newEnv(t, nil), context.Background()
			v, err := e.svc.StartDrillSet(ctx, e.user, string(level), "ip")
			if err != nil {
				t.Fatal(err)
			}
			if v.Level != level || v.Total != want {
				t.Fatalf("level %s total %d, want %s %d", v.Level, v.Total, level, want)
			}
			// A small class gives a short set, never drills of another class.
			if got := itemLevels(t, e, v.SessionID); len(got) != 1 || got[level] != want {
				t.Fatalf("items per class = %v", got)
			}
		})
	}
}

func TestDrillClassIsRememberedPerUser(t *testing.T) {
	e, ctx := newEnv(t, nil), context.Background()
	d, err := e.svc.Dashboard(ctx, e.user)
	if err != nil || d.DrillLevel != content.LevelBeginner {
		t.Fatalf("a new user starts as a beginner: %v %v", d.DrillLevel, err)
	}
	if _, err := e.svc.StartDrillSet(ctx, e.user, "advanced", "ip"); err != nil {
		t.Fatal(err)
	}
	u, _ := e.store.UserByID(ctx, e.user.ID)
	if d, _ = e.svc.Dashboard(ctx, u); d.DrillLevel != content.LevelAdvanced {
		t.Fatalf("saved class = %s", d.DrillLevel)
	}
	// No class in the request: the saved one is used.
	if v, err := e.svc.StartDrillSet(ctx, u, "", "ip"); err != nil || v.Level != content.LevelAdvanced {
		t.Fatalf("level %s err %v", v.Level, err)
	}
	if other := e.newUser(t, "bob"); other.DrillLevel != "beginner" {
		t.Fatalf("another user's class changed: %s", other.DrillLevel)
	}
}

func TestDrillClassRejectsUnknownValue(t *testing.T) {
	e, ctx := newEnv(t, nil), context.Background()
	for _, bad := range []string{"expert", "Beginner", "1", "beginner "} {
		if _, err := e.svc.StartDrillSet(ctx, e.user, bad, "ip"); !errors.Is(err, app.ErrBadRequest) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	u, _ := e.store.UserByID(ctx, e.user.ID)
	if u.DrillLevel != "beginner" {
		t.Fatalf("a refused request changed the class to %s", u.DrillLevel)
	}
}

func TestDashboardCountsPerClass(t *testing.T) {
	e, ctx := newEnv(t, nil), context.Background()
	now := e.clock.Now()
	for id, next := range map[string]time.Time{"drill-va": now.Add(-time.Hour), "drill-vb": now.Add(time.Hour), "drill-pa": now.Add(-time.Hour), "drill-gone": now.Add(-time.Hour)} {
		if err := e.store.UpsertProgress(ctx, e.user.ID, srs.Progress{ContentID: id, Box: 2, PassCount: 1, NextReviewAt: next, LastAttemptedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	d, err := e.svc.Dashboard(ctx, e.user)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Levels) != 3 {
		t.Fatalf("levels: %+v", d.Levels)
	}
	b, m, a := d.Levels[0], d.Levels[1], d.Levels[2]
	if b.Level != content.LevelBeginner || b.Total != 12 || b.Seen != 2 || b.Due != 1 {
		t.Errorf("beginner: %+v", b)
	}
	if m.Total != 4 || m.Seen != 1 || m.Due != 1 || a.Total != 2 || a.Seen != 0 {
		t.Errorf("intermediate %+v advanced %+v", m, a)
	}
}

// TestUpgradeKeepsOldProgress starts from a database of the version before
// classes, with results in it, and applies the new migrations.
func TestUpgradeKeepsOldProgress(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	// Take the database back to version 3.
	for _, q := range []string{"DROP TABLE reflex_progresses", "ALTER TABLE users DROP COLUMN drill_level", "DELETE FROM schema_migrations WHERE version = 4",
		`INSERT INTO users (username, password_hash, display_name, created_at, updated_at) VALUES ('old', 'x', 'Old', '2026-12-20T00:00:00Z', '2026-12-20T00:00:00Z')`} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	store := sqlite.NewStore(db)
	at := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC)
	want := srs.Progress{ContentID: "drill-file-ops-006", Box: 4, PassCount: 7, FailCount: 2, BestTimeSec: 31, NextReviewAt: at.Add(24 * time.Hour), LastAttemptedAt: at}
	if err := store.UpsertProgress(ctx, 1, want); err != nil {
		t.Fatal(err)
	}
	if err := store.AddDailyStat(ctx, 1, "2026-12-20", 12, 1, 900); err != nil {
		t.Fatal(err)
	}
	if n, err := sqlite.Migrate(ctx, db); err != nil || len(n) != 1 {
		t.Fatalf("migrate: %v %v", n, err)
	}
	u, err := store.UserByID(ctx, 1)
	if err != nil || u.DrillLevel != "beginner" || u.Username != "old" {
		t.Fatalf("user %+v err %v", u, err)
	}
	all, err := store.Progress(ctx, 1)
	if err != nil || all["drill-file-ops-006"] != want {
		t.Fatalf("progress %+v err %v", all, err)
	}
	stats, err := store.DailyStats(ctx, 1, "2026-12-20", "2026-12-20")
	if err != nil || len(stats) != 1 || stats[0].DrillsSolvedCount != 12 {
		t.Fatalf("daily %+v err %v", stats, err)
	}
}

// TestSetsRotateThroughTheRealClasses plays many sets of every class over
// the shipped drills: no other class, no repeat inside a set or before the
// class is used up, and every category met early.
func TestSetsRotateThroughTheRealClasses(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	for _, level := range content.Levels {
		t.Run(string(level), func(t *testing.T) {
			order := map[content.DrillCategory]int{}
			for i, c := range content.DrillCategories {
				order[c] = i
			}
			var all []srs.Candidate
			for _, d := range cat.Drills {
				if d.Level() == level {
					all = append(all, srs.Candidate{ID: d.ID, Difficulty: d.Difficulty, Core: d.Core, Category: order[d.Category]})
				}
			}
			prog, now, seen := map[string]srs.Progress{}, t0, map[string]int{}
			sets := len(all)/10 + 6
			for n := 0; n < sets; n++ {
				set := srs.ComposeSet(all, prog, now, 10)
				if len(set) != 10 {
					t.Fatalf("set %d has %d drills", n, len(set))
				}
				cats, inSet := map[content.DrillCategory]bool{}, map[string]bool{}
				for _, id := range set {
					d := cat.Drills[id]
					if d.Level() != level || inSet[id] {
						t.Fatalf("set %d: %s (class %s, repeated %v)", n, id, d.Level(), inSet[id])
					}
					if seen[id] > 0 && len(seen) < len(all)-9 {
						t.Fatalf("set %d repeats %s while %d drills are still new", n, id, len(all)-len(seen))
					}
					inSet[id], cats[d.Category] = true, true
					seen[id]++
					prog[id] = srs.Apply(prog[id], srs.Outcome{Passed: true, FirstTry: true}, now)
					now = now.Add(time.Minute)
				}
				if n == 0 && len(cats) < 8 {
					t.Errorf("the first set covers only %d categories", len(cats))
				}
			}
			if len(seen) != len(all) {
				t.Errorf("%d of %d drills were served in %d sets", len(seen), len(all), sets)
			}
		})
	}
}
