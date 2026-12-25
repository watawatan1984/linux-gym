package unit_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

var ctx = context.Background()

func TestDrillSetLifecycle(t *testing.T) {
	e := newEnv(t, nil)
	v, err := e.svc.StartDrillSet(ctx, e.user, "", "1.2.3.4")
	if err != nil {
		t.Fatal(err)
	}
	if v.Total != 10 || v.Position != 0 || v.Item == nil || v.Status != "running" {
		t.Fatalf("bad view %+v", v)
	}
	if len(v.Item.Hints) != 0 || v.Item.HintsAvailable != 2 {
		t.Fatalf("hints must be hidden until requested: %+v", v.Item)
	}
	spec := e.drill.specs["lg-"+v.SessionID[:20]]
	if spec.MemoryBytes != 256<<20 || spec.PidsLimit != 128 || spec.Privileged {
		t.Fatalf("limits not applied: %+v", spec)
	}
	// Failing verify: output sanitised (no ANSI), no advance.
	r, err := e.svc.VerifyDrill(ctx, e.user, v.SessionID, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Passed || strings.Contains(r.Output, "\x1b") || r.State.Position != 0 || r.State.Item.Attempts != 1 {
		t.Fatalf("unexpected %+v", r)
	}
	// Hint, then pass: advances; SRS holds the box (not first try, hint used).
	if hv, err := e.svc.DrillHint(ctx, e.user, v.SessionID); err != nil || len(hv.Item.Hints) != 1 {
		t.Fatalf("hint: %v %+v", err, hv.Item)
	}
	first := v.Item.ID
	e.drill.verifyPass = true
	e.clock.add(30 * time.Second)
	r, err = e.svc.VerifyDrill(ctx, e.user, v.SessionID, "")
	if err != nil || !r.Passed || r.State.Position != 1 || r.State.TodaySolved != 1 {
		t.Fatalf("pass: %v %+v", err, r)
	}
	prog, _ := e.store.Progress(ctx, e.user.ID)
	if p := prog[first]; p.Box != 1 || p.PassCount != 1 {
		t.Fatalf("SRS after hinted retry: %+v", p)
	}
	// Second item clean pass promotes.
	second := r.State.Item.ID
	r, _ = e.svc.VerifyDrill(ctx, e.user, v.SessionID, "")
	prog, _ = e.store.Progress(ctx, e.user.ID)
	if prog[second].Box != 2 {
		t.Fatalf("clean pass should promote to box 2: %+v", prog[second])
	}
	// Skip counts as failure.
	third := r.State.Item.ID
	if _, err := e.svc.SkipDrill(ctx, e.user, v.SessionID, ""); err != nil {
		t.Fatal(err)
	}
	prog, _ = e.store.Progress(ctx, e.user.ID)
	if prog[third].FailCount != 1 || prog[third].Box != 1 {
		t.Fatalf("skip: %+v", prog[third])
	}
	// Finish the set: the container is destroyed.
	for i := 3; i < 10; i++ {
		if _, err := e.svc.VerifyDrill(ctx, e.user, v.SessionID, ""); err != nil {
			t.Fatalf("item %d: %v", i, err)
		}
	}
	st, err := e.svc.DrillState(ctx, e.user, v.SessionID)
	if err != nil || !st.Completed || st.Status != "terminated" {
		t.Fatalf("set should be completed and terminated: %v %+v", err, st)
	}
	if e.drill.count() != 0 {
		t.Fatal("container must be destroyed after the set")
	}
	if _, err := e.svc.VerifyDrill(ctx, e.user, v.SessionID, ""); !errors.Is(err, app.ErrInvalidState) {
		t.Fatalf("verify after completion: %v", err)
	}
}

func TestScriptsAreNeverExposed(t *testing.T) {
	e := newEnv(t, nil)
	v, err := e.svc.StartDrillSet(ctx, e.user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	// Every exec carried the script on stdin, and no exec wrote a file.
	for _, x := range e.drill.execs {
		if strings.Contains(x, "cat >") && strings.Contains(x, "VERIFY") {
			t.Fatal("verify script must never be written into the sandbox")
		}
	}
	_ = v
}

func TestOneActiveSessionPerUserAndCapacity(t *testing.T) {
	e := newEnv(t, nil)
	a, _ := e.svc.StartDrillSet(ctx, e.user, "", "")
	b, err := e.svc.StartDrillSet(ctx, e.user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	old, _ := e.store.LabSession(ctx, a.SessionID)
	if old.Status != session.StatusTerminated || old.EndReason != session.EndReplaced {
		t.Fatalf("previous session should be replaced: %+v", old)
	}
	if e.drill.count() != 1 {
		t.Fatalf("expected exactly one container, got %d", e.drill.count())
	}
	bob, carol := e.newUser(t, "bob"), e.newUser(t, "carol")
	if _, err := e.svc.StartDrillSet(ctx, bob, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.StartDrillSet(ctx, carol, "", ""); !errors.Is(err, app.ErrLimitReached) {
		t.Fatalf("capacity must be enforced, got %v", err)
	}
	// Ownership: bob cannot touch alice's session.
	if _, err := e.svc.DrillState(ctx, bob, b.SessionID); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("cross-user access: %v", err)
	}
	if err := e.svc.EndSession(ctx, bob.ID, b.SessionID); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("cross-user end: %v", err)
	}
	if _, err := e.svc.OpenTerminal(ctx, bob, b.SessionID, 80, 24, ""); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("cross-user terminal: %v", err)
	}
}

func TestProvisioningFailureCleansUp(t *testing.T) {
	e := newEnv(t, nil)
	e.drill.failSetup = true
	if _, err := e.svc.StartDrillSet(ctx, e.user, "", ""); !errors.Is(err, app.ErrSandboxFailed) {
		t.Fatalf("want sandbox failure, got %v", err)
	}
	if e.drill.count() != 0 {
		t.Fatal("failed provisioning must not leak containers")
	}
	act, _ := e.store.ActiveLabSessions(ctx)
	if len(act) != 0 {
		t.Fatalf("failed session must end terminated, active: %+v", act)
	}
	e.drill.failSetup = false
	e.drill.failCreate = errors.New("daemon down")
	if _, err := e.svc.StartDrillSet(ctx, e.user, "", ""); err == nil {
		t.Fatal("create failure must surface")
	}
}

func TestReaperIdleAndMaxLifetimeAndRetry(t *testing.T) {
	e := newEnv(t, nil)
	v, _ := e.svc.StartDrillSet(ctx, e.user, "", "")
	e.clock.add(29 * time.Minute)
	if r := e.svc.Reap(ctx); r.Terminated != 0 {
		t.Fatal("not idle yet")
	}
	e.svc.Touch(ctx, v.SessionID)
	e.clock.add(29 * time.Minute)
	if r := e.svc.Reap(ctx); r.Terminated != 0 {
		t.Fatal("activity must reset the idle timer")
	}
	e.clock.add(2 * time.Minute)
	if r := e.svc.Reap(ctx); r.Terminated != 1 {
		t.Fatalf("idle session must be reaped: %+v", r)
	}
	l, _ := e.store.LabSession(ctx, v.SessionID)
	if l.EndReason != session.EndIdle || e.drill.count() != 0 {
		t.Fatalf("reaped: %+v", l)
	}
	// Max lifetime even when active; failed teardown is retried later.
	v2, _ := e.svc.StartDrillSet(ctx, e.user, "", "")
	for i := 0; i < 9; i++ {
		e.clock.add(29 * time.Minute)
		e.svc.Touch(ctx, v2.SessionID)
	}
	e.drill.destroyErr = errors.New("transient")
	if r := e.svc.Reap(ctx); r.Errors == 0 {
		t.Fatal("teardown error must be reported")
	}
	l, _ = e.store.LabSession(ctx, v2.SessionID)
	if l.Status != session.StatusTerminating {
		t.Fatalf("interrupted teardown keeps terminating status, got %s", l.Status)
	}
	e.drill.destroyErr = nil
	if r := e.svc.Reap(ctx); r.Terminated != 1 {
		t.Fatalf("retry should finish teardown: %+v", r)
	}
}

func TestReconcileAfterCrash(t *testing.T) {
	e := newEnv(t, nil)
	v, _ := e.svc.StartDrillSet(ctx, e.user, "", "")
	// Orphan instance created outside our DB (e.g. crash mid-provisioning).
	e.drill.Create(ctx, sandboxSpec("lg-orphan", "nope"))
	// Session whose instance disappeared (host reboot).
	bob := e.newUser(t, "bob")
	v2, _ := e.svc.StartDrillSet(ctx, bob, "", "")
	delete(e.drill.instances, "lg-"+v2.SessionID[:20])
	res, err := e.svc.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.OrphanInstancesRemoved != 1 || res.SessionsClosed != 1 {
		t.Fatalf("reconcile: %+v", res)
	}
	if l, _ := e.store.LabSession(ctx, v.SessionID); l.Status != session.StatusRunning {
		t.Fatalf("healthy session must survive reconciliation: %s", l.Status)
	}
	if l, _ := e.store.LabSession(ctx, v2.SessionID); l.Status != session.StatusTerminated || l.EndReason != session.EndReconciled {
		t.Fatalf("vanished session must be closed: %+v", l)
	}
}

// After a Docker/Incus restart the containers are stopped (or gone) while
// the DB still says running. The reaper must notice and close the session
// instead of leaving the learner with a dead terminal until the idle timeout.
func TestReaperClosesSessionsWhoseInstanceDied(t *testing.T) {
	e := newEnv(t, nil)
	v, _ := e.svc.StartDrillSet(ctx, e.user, "", "")
	bob := e.newUser(t, "bob")
	v2, _ := e.svc.StartDrillSet(ctx, bob, "", "")
	// The runtime cannot be listed (daemon down): never guess, keep sessions.
	e.drill.listErr = errors.New("daemon down")
	if r := e.svc.Reap(ctx); r.Terminated != 0 {
		t.Fatalf("must not terminate when the runtime cannot be listed: %+v", r)
	}
	e.drill.listErr = nil
	e.drill.stop("lg-" + v.SessionID[:20])
	delete(e.drill.instances, "lg-"+v2.SessionID[:20])
	if r := e.svc.Reap(ctx); r.Terminated != 2 {
		t.Fatalf("dead instances must be reaped: %+v", r)
	}
	for _, id := range []string{v.SessionID, v2.SessionID} {
		l, _ := e.store.LabSession(ctx, id)
		if l.Status != session.StatusTerminated || l.EndReason != session.EndError {
			t.Fatalf("session %s: %+v", id, l)
		}
	}
	if e.drill.count() != 0 {
		t.Fatal("stopped instance must be destroyed")
	}
	// A healthy session is untouched.
	v3, _ := e.svc.StartDrillSet(ctx, e.user, "", "")
	if r := e.svc.Reap(ctx); r.Terminated != 0 {
		t.Fatalf("healthy session reaped: %+v", r)
	}
	if l, _ := e.store.LabSession(ctx, v3.SessionID); l.Status != session.StatusRunning {
		t.Fatal(l.Status)
	}
}

// Reconcile must not keep a session whose container exists but is stopped.
func TestReconcileTreatsStoppedInstanceAsDead(t *testing.T) {
	e := newEnv(t, nil)
	v, _ := e.svc.StartDrillSet(ctx, e.user, "", "")
	e.drill.stop("lg-" + v.SessionID[:20])
	res, err := e.svc.Reconcile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.SessionsClosed != 1 || res.OrphanInstancesRemoved != 1 || e.drill.count() != 0 {
		t.Fatalf("reconcile: %+v count=%d", res, e.drill.count())
	}
}

func TestScenarioFlowWithSnapshotResetAndQuiz(t *testing.T) {
	e := newEnv(t, nil)
	v, err := e.svc.StartScenario(ctx, e.user, "ub-01-disk-full", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Hints) != 0 || v.Quiz != nil {
		t.Fatal("hints and quiz must be hidden initially")
	}
	if _, err := e.svc.ScenarioHint(ctx, e.user, v.SessionID, 3); !errors.Is(err, app.ErrBadRequest) {
		t.Fatalf("hint levels must open in order, got %v", err)
	}
	v, _ = e.svc.ScenarioHint(ctx, e.user, v.SessionID, 1)
	v, _ = e.svc.ScenarioHint(ctx, e.user, v.SessionID, 2)
	if len(v.Hints) != 2 || v.MaxHintLevel != 2 {
		t.Fatalf("hints: %+v", v)
	}
	if _, err := e.svc.ResetScenario(ctx, e.user, v.SessionID, ""); err != nil {
		t.Fatal(err)
	}
	if e.incus.execs[len(e.incus.execs)-1] != "RESTORE" {
		t.Fatal("reset must restore the post-setup snapshot")
	}
	if _, err := e.svc.AnswerQuiz(ctx, e.user, v.SessionID, 1, ""); !errors.Is(err, app.ErrInvalidState) {
		t.Fatal("quiz must not open before verification")
	}
	e.incus.verifyPass = true
	_, v, err = e.svc.VerifyScenario(ctx, e.user, v.SessionID, "")
	if err != nil || !v.Verified || v.Quiz == nil || len(v.Quiz.Choices) != 3 {
		t.Fatalf("verify: %v %+v", err, v)
	}
	if _, err := e.svc.AnswerQuiz(ctx, e.user, v.SessionID, 9, ""); !errors.Is(err, app.ErrBadRequest) {
		t.Fatal("out-of-range choice must be rejected")
	}
	q, err := e.svc.AnswerQuiz(ctx, e.user, v.SessionID, 1, "")
	if err != nil || !q.Correct || q.Explanation == "" {
		t.Fatalf("quiz: %v %+v", err, q)
	}
	comps, _ := e.store.ScenarioCompletions(ctx, e.user.ID)
	c := comps["ub-01-disk-full"]
	if c.Status != "completed" || c.ClearCount != 1 || !c.QuizPassed || c.MaxHintLevelUsed != 2 {
		t.Fatalf("completion: %+v", c)
	}
	if e.incus.count() != 0 {
		t.Fatal("instance must be destroyed after the quiz")
	}
}

func TestPrivilegedScenarioRefusedUnlessEnabled(t *testing.T) {
	e := newEnv(t, nil)
	if _, err := e.svc.StartScenario(ctx, e.user, "nas-02-raid1-build", ""); !errors.Is(err, app.ErrFeatureOff) {
		t.Fatalf("privileged scenario must be refused by default, got %v", err)
	}
	list, _ := e.svc.ListScenarios(ctx, e.user.ID)
	for _, s := range list {
		if s.ID == "nas-02-raid1-build" && (s.Available || s.Reason == "") {
			t.Fatalf("list must explain unavailability: %+v", s)
		}
	}
}

func TestNASScenarioLoopAllocationAndQuarantine(t *testing.T) {
	e := newEnv(t, func(d *app.Deps) { d.Limits.AllowPrivilegedScenarios = true })
	e.loops.busy[1] = true // held by the host: must be skipped
	v, err := e.svc.StartScenario(ctx, e.user, "nas-02-raid1-build", "")
	if err != nil {
		t.Fatal(err)
	}
	l, _ := e.store.LabSession(ctx, v.SessionID)
	if len(l.AllocatedLoops) != 2 || l.AllocatedLoops[0] != 2 || l.AllocatedLoops[1] != 3 {
		t.Fatalf("allocation must skip quarantined loop1: %v", l.AllocatedLoops)
	}
	if len(e.loops.wiped) != 2 {
		t.Fatalf("allocated loops must be wiped: %v", e.loops.wiped)
	}
	spec := e.incus.specs[l.InstanceName]
	if !spec.Privileged || len(spec.BlockDevices) != 2 || spec.BlockDevices[0].GuestPath != "/dev/xvda" {
		t.Fatalf("spec: %+v", spec)
	}
	// A second NAS session cannot get disks (only 2 free, quarantined 1).
	bob := e.newUser(t, "bob")
	if _, err := e.svc.StartScenario(ctx, bob, "nas-02-raid1-build", ""); !errors.Is(err, app.ErrLimitReached) {
		t.Fatalf("pool exhaustion must surface as capacity, got %v", err)
	}
	if e.incus.count() != 1 {
		t.Fatalf("failed start must not leak instances: %d", e.incus.count())
	}
	// Reset with disks re-provisions (snapshots do not cover passthrough disks).
	before := len(e.loops.wiped)
	if _, err := e.svc.ResetScenario(ctx, e.user, v.SessionID, ""); err != nil {
		t.Fatal(err)
	}
	if len(e.loops.wiped) != before+2 {
		t.Fatal("disk reset must re-wipe the loop devices")
	}
	if err := e.svc.EndSession(ctx, e.user.ID, v.SessionID); err != nil {
		t.Fatal(err)
	}
	allocs, _ := e.store.AllocatedLoops(ctx)
	if len(allocs) != 0 {
		t.Fatalf("loops must be released: %v", allocs)
	}
}

func TestLoginSecurity(t *testing.T) {
	e := newEnv(t, nil)
	if _, err := e.svc.Login(ctx, "alice", "wrong-password!", "10.0.0.1", "ua"); !errors.Is(err, app.ErrUnauthorized) {
		t.Fatal(err)
	}
	if _, err := e.svc.Login(ctx, "nobody", "whatever-password", "10.0.0.1", "ua"); !errors.Is(err, app.ErrUnauthorized) {
		t.Fatal(err)
	}
	l, err := e.svc.Login(ctx, "ALICE", "correct-horse-battery", "10.0.0.2", "ua")
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.Authenticate(ctx, l.Token)
	if err != nil || p.User.Username != "alice" || !app.CheckCSRF(p, l.CSRFToken) || app.CheckCSRF(p, "x") || app.CheckCSRF(p, "") {
		t.Fatalf("auth: %v", err)
	}
	// Tokens are stored hashed.
	if _, err := e.store.AuthSessionByHash(ctx, l.Token); err == nil {
		t.Fatal("raw token must not be a storage key")
	}
	// Idle expiry.
	e.clock.add(61 * time.Minute)
	if _, err := e.svc.Authenticate(ctx, l.Token); !errors.Is(err, app.ErrUnauthorized) {
		t.Fatal("idle session must expire")
	}
	// Brute force lockout per IP.
	for i := 0; i < 3; i++ {
		e.svc.Login(ctx, "x"+string(rune('a'+i)), "bad-password-xx", "10.9.9.9", "")
	}
	if _, err := e.svc.Login(ctx, "alice", "correct-horse-battery", "10.9.9.9", ""); !errors.Is(err, app.ErrRateLimited) {
		t.Fatalf("IP must be locked out, got %v", err)
	}
	// Password reset revokes sessions.
	l2, _ := e.svc.Login(ctx, "alice", "correct-horse-battery", "10.0.0.3", "")
	if err := e.svc.SetPassword(ctx, "alice", "another-long-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Authenticate(ctx, l2.Token); err == nil {
		t.Fatal("password reset must revoke sessions")
	}
	if err := app.ValidatePassword("short"); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := e.svc.CreateUser(ctx, "Bad User", "correct-horse-battery"); !errors.Is(err, app.ErrBadRequest) {
		t.Fatal("bad username accepted")
	}
}

func TestDashboardStreakUsesConfiguredTimezone(t *testing.T) {
	e := newEnv(t, nil)
	// 2026-12-20 01:00 UTC is 10:00 JST on the 20th.
	_ = e.store.AddDailyStat(ctx, e.user.ID, "2026-12-19", 3, 0, 60)
	_ = e.store.AddDailyStat(ctx, e.user.ID, "2026-12-18", 1, 0, 60)
	d, err := e.svc.Dashboard(ctx, e.user)
	if err != nil {
		t.Fatal(err)
	}
	if d.StreakDays != 2 || d.TodaySolved != 0 || d.NewDrills != 18 {
		t.Fatalf("dashboard: %+v", d)
	}
	_ = e.store.AddDailyStat(ctx, e.user.ID, "2026-12-20", 1, 0, 60)
	d, _ = e.svc.Dashboard(ctx, e.user)
	if d.StreakDays != 3 || d.TodaySolved != 1 {
		t.Fatalf("dashboard after today: %+v", d)
	}
}
