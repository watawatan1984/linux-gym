package unit_test

import (
	"context"
	"errors"
	"testing"
)

// The first container after a service start is several seconds slower than
// the rest (measured in the bench workflow), so serve warms the drill
// runtime once in the background. It must leave nothing behind and touch no
// session.
func TestWarmUpStartsAndRemovesOneThrowawayInstance(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	if err := e.svc.WarmUp(ctx); err != nil {
		t.Fatalf("warm up: %v", err)
	}
	if len(e.drill.specs) != 1 {
		t.Fatalf("want one instance created, got %d", len(e.drill.specs))
	}
	if len(e.drill.instances) != 0 {
		t.Fatalf("warm-up instance left behind: %v", e.drill.instances)
	}
	if len(e.drill.execs) == 0 {
		t.Fatal("warm-up should run a command inside the instance")
	}
	active, err := e.store.ActiveLabSessions(ctx)
	if err != nil || len(active) != 0 {
		t.Fatalf("warm-up must not create sessions: %v %v", active, err)
	}
}

func TestWarmUpReportsCreateFailureAndLeavesNothing(t *testing.T) {
	e := newEnv(t, nil)
	e.drill.failCreate = errors.New("docker down")
	if err := e.svc.WarmUp(context.Background()); err == nil {
		t.Fatal("want error when the runtime cannot create")
	}
	if len(e.drill.instances) != 0 {
		t.Fatal("nothing should be left")
	}
}
