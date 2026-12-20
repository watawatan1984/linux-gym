//go:build integration

package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/contenttest"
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
	if len(cat.Drills) < 30 {
		t.Fatalf("expected at least 30 drills, got %d", len(cat.Drills))
	}
	ref := startInstance(t, rt)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	for _, r := range contenttest.RunDrills(ctx, rt, ref, cat, os.Getenv("LINUXGYM_DRILL_FILTER")) {
		if !r.OK {
			t.Errorf("%s: %s", r.ID, r.Problem)
		} else {
			t.Logf("%s ok (%s)", r.ID, r.Duration.Round(time.Millisecond))
		}
	}
}
