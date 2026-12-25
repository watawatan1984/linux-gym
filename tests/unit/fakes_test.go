package unit_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/infrastructure/sqlite"
)

// fakeRuntime is an in-memory sandbox backend.
type fakeRuntime struct {
	mu        sync.Mutex
	kind      string
	instances map[string]sandbox.Ref
	specs     map[string]sandbox.Spec
	execs     []string
	snapshots map[string]string
	// verifyPass decides verify results (scripts containing "VERIFY").
	verifyPass bool
	failCreate error
	failSetup  bool
	destroyErr error
	listErr    error
}

func newFake(kind string) *fakeRuntime {
	return &fakeRuntime{kind: kind, instances: map[string]sandbox.Ref{}, specs: map[string]sandbox.Spec{}, snapshots: map[string]string{}}
}

func (f *fakeRuntime) Kind() string               { return f.kind }
func (f *fakeRuntime) Ping(context.Context) error { return nil }
func (f *fakeRuntime) Create(_ context.Context, s sandbox.Spec) (sandbox.Ref, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failCreate != nil {
		return sandbox.Ref{}, f.failCreate
	}
	r := sandbox.Ref{Name: s.Name, SessionID: s.SessionID, Running: true}
	f.instances[s.Name] = r
	f.specs[s.Name] = s
	return r, nil
}
func (f *fakeRuntime) Exec(_ context.Context, ref sandbox.Ref, req sandbox.ExecRequest) (sandbox.ExecResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.instances[ref.Name]; !ok {
		return sandbox.ExecResult{}, sandbox.ErrNotFound
	}
	in := string(req.Stdin)
	f.execs = append(f.execs, in)
	switch {
	case strings.Contains(in, "VERIFY"):
		if f.verifyPass {
			return sandbox.ExecResult{ExitCode: 0, Output: []byte("ok\n")}, nil
		}
		return sandbox.ExecResult{ExitCode: 1, Output: []byte("\x1b[31mnot yet\x1b[0m\n")}, nil
	case strings.Contains(in, "SETUP") && f.failSetup:
		return sandbox.ExecResult{ExitCode: 2, Output: []byte("boom")}, nil
	}
	return sandbox.ExecResult{ExitCode: 0}, nil
}
func (f *fakeRuntime) Shell(context.Context, sandbox.Ref, sandbox.ShellRequest) (sandbox.Shell, error) {
	return &fakeShell{}, nil
}
func (f *fakeRuntime) Snapshot(_ context.Context, ref sandbox.Ref, name string) error {
	if f.kind == "docker" {
		return sandbox.ErrUnsupported
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.snapshots[ref.Name] = name
	return nil
}
func (f *fakeRuntime) Restore(_ context.Context, ref sandbox.Ref, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.snapshots[ref.Name] != name {
		return errors.New("no such snapshot")
	}
	f.execs = append(f.execs, "RESTORE")
	return nil
}
func (f *fakeRuntime) Destroy(_ context.Context, ref sandbox.Ref) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.destroyErr != nil {
		return f.destroyErr
	}
	delete(f.instances, ref.Name)
	return nil
}
func (f *fakeRuntime) List(context.Context) ([]sandbox.Ref, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listErr != nil {
		return nil, f.listErr
	}
	var out []sandbox.Ref
	for _, r := range f.instances {
		out = append(out, r)
	}
	return out, nil
}

// stop simulates a daemon restart that left the instance stopped.
func (f *fakeRuntime) stop(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := f.instances[name]
	r.Running = false
	f.instances[name] = r
}
func (f *fakeRuntime) count() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.instances) }

type fakeShell struct{ closed bool }

func (s *fakeShell) Read([]byte) (int, error)                     { return 0, io.EOF }
func (s *fakeShell) Write(p []byte) (int, error)                  { return len(p), nil }
func (s *fakeShell) Close() error                                 { s.closed = true; return nil }
func (s *fakeShell) Resize(context.Context, uint16, uint16) error { return nil }

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fakeClock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

type fakeLoops struct {
	busy  map[int]bool
	wiped []int
}

func (l *fakeLoops) Check(i int) error {
	if l.busy[i] {
		return errors.New("busy")
	}
	return nil
}
func (l *fakeLoops) Wipe(i int) error        { l.wiped = append(l.wiped, i); return nil }
func (l *fakeLoops) DevicePath(i int) string { return "/dev/loop" + string(rune('0'+i)) }

const script = "#!/usr/bin/env bash\nset -euo pipefail\n"

func testCatalog() *content.Catalog {
	cat := &content.Catalog{Drills: map[string]*content.Drill{}, Scenarios: map[string]*content.Scenario{}}
	// 12 beginner drills, 4 intermediate and 2 advanced ones.
	for _, g := range []struct {
		c             content.DrillCategory
		n, difficulty int
	}{{content.CatVim, 4, 1}, {content.CatNano, 4, 1}, {content.CatFileOps, 4, 1}, {content.CatPermUser, 4, 2}, {content.CatTextPipe, 2, 3}} {
		c := g.c
		for j := 0; j < g.n; j++ {
			id := "drill-" + string(c[0]) + string(rune('a'+j))
			id = strings.ReplaceAll(id, "_", "-")
			cat.Drills[id] = &content.Drill{ID: id, Category: c, Title: id, Difficulty: g.difficulty, EstimatedSeconds: 60,
				Prompt: "p", SetupScript: script + "# SETUP\n", VerifyScript: script + "# VERIFY\n", SolutionScript: script, WrongScript: script,
				Hints: []string{"h1", "h2"}, Status: content.StatusReady}
		}
	}
	cat.Reflex = testReflex()
	mk := func(id string, privileged bool, disks int) *content.Scenario {
		s := &content.Scenario{ID: id, Category: content.ScnUbuntu, Title: id, Difficulty: 2, Description: "d", Objectives: []string{"o"},
			Hints:       []content.Hint{{Level: 1, Text: "l1"}, {Level: 2, Text: "l2"}, {Level: 3, Text: "l3"}},
			ReviewQuiz:  content.Quiz{Question: "q", Choices: []string{"a", "b", "c"}, CorrectIndex: 1, Explanation: "because"},
			SetupScript: script + "# SETUP\n", VerifyScript: script + "# VERIFY\n", SolutionScript: script + "# SOLVE\n",
			WrongScript: script + "# WRONG\n", Status: content.StatusReady}
		s.Runtime.Type, s.Runtime.BaseImage, s.Runtime.Privileged = content.RuntimeIncus, "dojo-ubuntu-2404", privileged
		s.Runtime.BlockDevices.Count, s.Runtime.BlockDevices.SizeMB = disks, 200
		s.Runtime.Limits.Memory, s.Runtime.Limits.CPU = "512MiB", "2"
		return s
	}
	cat.Scenarios["ub-01-disk-full"] = mk("ub-01-disk-full", false, 0)
	cat.Scenarios["nas-02-raid1-build"] = mk("nas-02-raid1-build", true, 2)
	return cat
}

// testReflex has 10 beginner cards (two wordings each) and one per other class.
func testReflex() []*content.ReflexCard {
	var out []*content.ReflexCard
	for i := 0; i < 10; i++ {
		out = append(out, &content.ReflexCard{ID: "rx-cat-" + string(rune('a'+i)), Command: "cat", Level: content.LevelBeginner,
			Prompt: "{f} の中身を見る", Accept: []string{"cat {f}"}, Reject: []string{"ls {f}"}, Explain: "e",
			Variants: []map[string]string{{"f": "one" + string(rune('a'+i))}, {"f": "two" + string(rune('a'+i))}}})
	}
	return append(out,
		&content.ReflexCard{ID: "rx-restart", Command: "systemctl", Level: content.LevelIntermediate, Prompt: "nginx を再起動",
			Accept: []string{"sudo systemctl restart nginx"}, Reject: []string{"systemctl restart nginx"}, Explain: "e"},
		&content.ReflexCard{ID: "rx-du", Command: "du", Level: content.LevelAdvanced, Prompt: "大きい順に並べる",
			Accept: []string{"du -sh * | sort -rh"}, Reject: []string{"du -sh *"}, Explain: "e"})
}

type env struct {
	svc   *app.Service
	store *sqlite.Store
	drill *fakeRuntime
	incus *fakeRuntime
	loops *fakeLoops
	clock *fakeClock
	user  ports.User
	db    *sql.DB
}

func newEnv(t *testing.T, mod func(*app.Deps)) *env {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := sqlite.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	e := &env{db: db, store: sqlite.NewStore(db), drill: newFake("docker"), incus: newFake("incus"), loops: &fakeLoops{busy: map[int]bool{}},
		clock: &fakeClock{t: time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC)}}
	h := &app.CatalogHolder{}
	h.Set(testCatalog())
	d := app.Deps{Store: e.store, Catalog: h, DrillRT: e.drill, ScenRT: e.incus, Loops: e.loops, Clock: e.clock,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Limits: app.Limits{MaxActiveSessions: 2, IdleTimeout: 30 * time.Minute, MaxLifetime: 4 * time.Hour, DrillImage: "img",
			DrillMemory: 256 << 20, DrillCPUs: 1, DrillPids: 128, DrillSetSize: 10, LoopIndexes: []int{1, 2, 3},
			AuthIdleTTL: time.Hour, AuthAbsoluteTTL: 24 * time.Hour, LoginMaxFails: 3, LoginFailWindow: 15 * time.Minute,
			Location: mustLoc("Asia/Tokyo"), AuditRetention: 400 * 24 * time.Hour}}
	if mod != nil {
		mod(&d)
	}
	e.svc = app.New(d)
	id, err := e.svc.CreateUser(context.Background(), "alice", "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	e.user, _ = e.store.UserByID(context.Background(), id)
	return e
}

func mustLoc(n string) *time.Location {
	l, err := time.LoadLocation(n)
	if err != nil {
		panic(err)
	}
	return l
}

func (e *env) newUser(t *testing.T, name string) ports.User {
	id, err := e.svc.CreateUser(context.Background(), name, "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := e.store.UserByID(context.Background(), id)
	return u
}

func sandboxSpec(name, sid string) sandbox.Spec {
	return sandbox.Spec{Name: name, SessionID: sid, Image: "img", MemoryBytes: 64 << 20, CPUs: 1, PidsLimit: 32}
}
