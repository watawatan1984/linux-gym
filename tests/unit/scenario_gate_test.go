package unit_test

import (
	"context"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/contenttest"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

// worldRuntime models a scenario world: "# SOLVE" fixes it, "# WRONG" only
// half-fixes it, a restore or re-provision breaks it again.
type worldRuntime struct {
	*fakeRuntime
	solved, half bool
	// wrongPasses makes verify accept the half fix (a buggy verify.sh).
	wrongPasses bool
	// otherAfterReset makes a reset come back with a different symptom
	// (e.g. the instance was not fully booted yet).
	otherAfterReset, restored bool
}

func (w *worldRuntime) Exec(ctx context.Context, ref sandbox.Ref, req sandbox.ExecRequest) (sandbox.ExecResult, error) {
	in := string(req.Stdin)
	switch {
	case strings.Contains(in, "# SOLVE"):
		w.solved = true
	case strings.Contains(in, "# WRONG"):
		w.half = true
	case strings.Contains(in, "# SETUP"):
		w.solved, w.half = false, false
	case strings.Contains(in, "# VERIFY"):
		w.fakeRuntime.verifyPass = w.solved || (w.half && w.wrongPasses)
		if w.restored && w.otherAfterReset && !w.fakeRuntime.verifyPass {
			return sandbox.ExecResult{ExitCode: 1, Output: []byte("Failed to connect to bus\n")}, nil
		}
	}
	return w.fakeRuntime.Exec(ctx, ref, req)
}

func (w *worldRuntime) Restore(ctx context.Context, ref sandbox.Ref, name string) error {
	w.solved, w.half, w.restored = false, false, true
	return w.fakeRuntime.Restore(ctx, ref, name)
}

func gateEnv(t *testing.T, wrongPasses bool) (*env, *worldRuntime) {
	w := &worldRuntime{fakeRuntime: newFake("incus"), wrongPasses: wrongPasses}
	e := newEnv(t, func(d *app.Deps) { d.ScenRT = w; d.Limits.AllowPrivilegedScenarios = true })
	return e, w
}

func TestScenarioGatePassesAGoodScenario(t *testing.T) {
	for _, id := range []string{"ub-01-disk-full", "nas-02-raid1-build"} {
		e, w := gateEnv(t, false)
		sc := testCatalog().Scenarios[id]
		r := contenttest.RunScenario(context.Background(), e.svc, w, e.user, sc)
		if !r.OK {
			t.Fatalf("%s: %s (steps %+v)", id, r.Problem, r.Steps)
		}
		var names []string
		for _, s := range r.Steps {
			names = append(names, s.Name)
		}
		want := "start verify-before wrong verify-wrong reset verify-after-reset solution verify-solution quiz destroyed"
		if got := strings.Join(names, " "); got != want {
			t.Fatalf("%s: steps %q, want %q", id, got, want)
		}
		if w.count() != 0 {
			t.Fatalf("%s: instance left behind", id)
		}
		if id == "nas-02-raid1-build" {
			if got, _ := e.store.AllocatedLoops(context.Background()); len(got) != 0 {
				t.Fatalf("loop devices not released: %v", got)
			}
		}
	}
}

func TestScenarioGateCatchesFalsePass(t *testing.T) {
	e, w := gateEnv(t, true)
	r := contenttest.RunScenario(context.Background(), e.svc, w, e.user, testCatalog().Scenarios["ub-01-disk-full"])
	if r.OK || !strings.Contains(r.Problem, "verify-wrong") || !strings.Contains(r.Problem, "false pass") {
		t.Fatalf("a verify.sh that accepts the wrong fix must fail the gate: %+v", r)
	}
	if w.count() != 0 {
		t.Fatal("a failed gate must still clean up its instance")
	}
}

func TestScenarioGateRequiresWrongScript(t *testing.T) {
	e, w := gateEnv(t, false)
	sc := *testCatalog().Scenarios["ub-01-disk-full"]
	sc.WrongScript = ""
	if r := contenttest.RunScenario(context.Background(), e.svc, w, e.user, &sc); r.OK || !strings.Contains(r.Problem, "wrong.sh") {
		t.Fatalf("missing wrong.sh must fail: %+v", r)
	}
}

func TestScenarioGateRequiresTheSameSymptomAfterReset(t *testing.T) {
	e, w := gateEnv(t, false)
	w.otherAfterReset = true
	r := contenttest.RunScenario(context.Background(), e.svc, w, e.user, testCatalog().Scenarios["ub-01-disk-full"])
	if r.OK || !strings.Contains(r.Problem, "verify-after-reset") {
		t.Fatalf("a reset that does not reproduce the original outage must fail the gate: %+v", r)
	}
}
