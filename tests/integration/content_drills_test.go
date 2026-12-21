//go:build integration

package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/contenttest"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
)

// TestEveryDrillIsGradable runs each drill: setup -> verify must fail ->
// solution -> verify must pass -> reset -> verify must fail again.
func TestEveryDrillIsGradable(t *testing.T) {
	rt := newRuntime(t)
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Drills) < 300 {
		t.Fatalf("expected at least 300 drills, got %d", len(cat.Drills))
	}
	// One container per worker; each drill re-prepares /workspace so the
	// order and worker a drill lands on do not matter.
	var refs []sandbox.Ref
	for i := 0; i < 4; i++ {
		refs = append(refs, startInstance(t, rt))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	results := contenttest.RunDrillsOn(ctx, rt, refs, cat, os.Getenv("LINUXGYM_DRILL_FILTER"))
	if f := os.Getenv("LINUXGYM_DRILL_FILTER"); f == "" && len(results) != len(cat.Drills) {
		t.Errorf("ran %d drills, catalog has %d", len(results), len(cat.Drills))
	}
	for _, r := range results {
		if !r.OK {
			t.Errorf("%s: %s", r.ID, r.Problem)
		} else {
			t.Logf("%s ok (%s)", r.ID, r.Duration.Round(time.Millisecond))
		}
	}
}
