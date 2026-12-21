package unit_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/labops"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
	"github.com/watawatan1984/linux-gym/src/infrastructure/config"
	"github.com/watawatan1984/linux-gym/src/infrastructure/dockerapi"
	"github.com/watawatan1984/linux-gym/src/infrastructure/loopdev"
	"github.com/watawatan1984/linux-gym/src/infrastructure/metrics"
	"github.com/watawatan1984/linux-gym/src/infrastructure/sqlite"
)

func TestMigrationsTamperAndDowngradeProtection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	applied, err := sqlite.Migrate(ctx, db)
	if err != nil || len(applied) == 0 {
		t.Fatalf("first migrate: %v %v", applied, err)
	}
	if again, err := sqlite.Migrate(ctx, db); err != nil || len(again) != 0 {
		t.Fatalf("migrate must be idempotent: %v %v", again, err)
	}
	if _, err := db.Exec("UPDATE schema_migrations SET checksum='x' WHERE version=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlite.Migrate(ctx, db); !errors.Is(err, sqlite.ErrMigrationTampered) {
		t.Fatalf("tampered migration must be refused, got %v", err)
	}
	if _, err := db.Exec("INSERT INTO schema_migrations VALUES (999,'future','c','now')"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlite.Migrate(ctx, db); err == nil || !strings.Contains(err.Error(), "newer than this binary") {
		t.Fatalf("downgrade must be refused, got %v", err)
	}
	var mode string
	_ = db.QueryRow("PRAGMA journal_mode").Scan(&mode)
	var fk int
	_ = db.QueryRow("PRAGMA foreign_keys").Scan(&fk)
	if mode != "wal" || fk != 1 {
		t.Fatalf("pragmas: journal=%s fk=%d", mode, fk)
	}
}

func TestAuditIsAppendOnlyAndBackupWorks(t *testing.T) {
	dir := t.TempDir()
	db, _ := sqlite.Open(filepath.Join(dir, "a.db"))
	defer db.Close()
	if _, err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO audit_events(at,action,outcome) VALUES('2026','x','success')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE audit_events SET action='y'`); err == nil || !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("audit update must fail, got %v", err)
	}
	dst := filepath.Join(dir, "backup.db")
	if err := sqlite.Backup(ctx, db, dst); err != nil {
		t.Fatal(err)
	}
	b, err := sqlite.Open(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := sqlite.IntegrityCheck(ctx, b); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = b.QueryRow("SELECT COUNT(*) FROM audit_events").Scan(&n)
	if n != 1 {
		t.Fatalf("backup content: %d rows", n)
	}
}

func TestLoopAllocationIsExclusive(t *testing.T) {
	e := newEnv(t, nil)
	now := time.Now()
	for _, id := range []string{"s1", "s2"} {
		l := session.Session{ID: id, UserID: e.user.ID, Mode: session.ModeScenario, RuntimeType: "incus", InstanceName: "lg-" + id,
			Status: session.StatusProvisioning, CreatedAt: now, LastActiveAt: now}
		if err := e.store.InsertLabSession(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	a, err := e.store.AllocateLoops(ctx, "s1", []int{10, 11, 12}, 2, now)
	if err != nil || len(a) != 2 {
		t.Fatal(a, err)
	}
	if _, err := e.store.AllocateLoops(ctx, "s2", []int{10, 11, 12}, 1, now); !errors.Is(err, sqlite.ErrNASBusy) {
		t.Fatalf("a second NAS lab must be refused while one holds devices, got %v", err)
	}
	if _, err := e.store.AllocateLoops(ctx, "s1", []int{10, 11, 12}, 2, now); !errors.Is(err, sqlite.ErrPoolExhausted) {
		t.Fatalf("over-allocation must fail, got %v", err)
	}
	if got, _ := e.store.AllocatedLoops(ctx); len(got) != 2 {
		t.Fatalf("failed allocation must roll back: %v", got)
	}
	if rel, _ := e.store.ReleaseLoops(ctx, "s1"); len(rel) != 2 {
		t.Fatal(rel)
	}
	if b, err := e.store.AllocateLoops(ctx, "s2", []int{10, 11, 12}, 3, now); err != nil || len(b) != 3 {
		t.Fatal(b, err)
	}
}

func envMap(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestConfig(t *testing.T) {
	base := map[string]string{"LINUXGYM_PUBLIC_ORIGIN": "https://dojo.example.ts.net", "LINUXGYM_DRILL_IMAGE": "ghcr.io/x/drill@sha256:abc"}
	c, err := config.Load(envMap(base))
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != "127.0.0.1:8080" || c.DrillMemory != 256<<20 || c.Location.String() != "Asia/Tokyo" || len(c.Warnings()) != 0 {
		t.Fatalf("defaults: %+v warnings=%v", c, c.Warnings())
	}
	bad := []map[string]string{
		{"LINUXGYM_DRILL_IMAGE": "x"},
		{"LINUXGYM_PUBLIC_ORIGIN": "http://dojo.example", "LINUXGYM_DRILL_IMAGE": "x"},
		{"LINUXGYM_PUBLIC_ORIGIN": "https://dojo.example/path", "LINUXGYM_DRILL_IMAGE": "x"},
		{"LINUXGYM_PUBLIC_ORIGIN": "https://d.example", "LINUXGYM_DRILL_IMAGE": "x", "LINUXGYM_DRILL_MEMORY": "1MiB"},
		{"LINUXGYM_PUBLIC_ORIGIN": "https://d.example", "LINUXGYM_DRILL_IMAGE": "x", "LINUXGYM_SESSION_IDLE_TIMEOUT": "5h", "LINUXGYM_SESSION_MAX_LIFETIME": "1h"},
		{"LINUXGYM_PUBLIC_ORIGIN": "https://d.example", "LINUXGYM_DRILL_IMAGE": "x", "LINUXGYM_TIMEZONE": "Mars/Olympus"},
		{"LINUXGYM_PUBLIC_ORIGIN": "https://d.example", "LINUXGYM_DRILL_IMAGE": "x", "LINUXGYM_ALLOW_PRIVILEGED_SCENARIOS": "maybe"},
	}
	for i, m := range bad {
		if _, err := config.Load(envMap(m)); err == nil {
			t.Errorf("case %d must be rejected: %v", i, m)
		}
	}
	dev := map[string]string{"LINUXGYM_PUBLIC_ORIGIN": "http://localhost:8080", "LINUXGYM_DRILL_IMAGE": "x:dev", "LINUXGYM_INSECURE_DEV": "true", "LINUXGYM_LISTEN": "0.0.0.0:8080"}
	c, err = config.Load(envMap(dev))
	if err != nil {
		t.Fatal(err)
	}
	if w := strings.Join(c.Warnings(), "|"); !strings.Contains(w, "digest") || !strings.Contains(w, "all interfaces") || !strings.Contains(w, "INSECURE_DEV") {
		t.Fatalf("warnings: %s", w)
	}
	for in, want := range map[string]int64{"512MiB": 512 << 20, "1GiB": 1 << 30, "64M": 64 << 20, "100": 100} {
		if got, err := config.ParseBytes(in); err != nil || got != want {
			t.Errorf("ParseBytes(%q) = %d, %v", in, got, err)
		}
	}
}

func TestDockerContainerConfigIsHardened(t *testing.T) {
	rt := dockerapi.NewRuntime("/nonexistent.sock")
	cfg, err := rt.BuildConfig(sandbox.Spec{Name: "lg-x", SessionID: "s", Image: "img", MemoryBytes: 256 << 20, CPUs: 1, PidsLimit: 128})
	if err != nil {
		t.Fatal(err)
	}
	h := cfg.HostConfig
	if !cfg.NetworkDisabled || h.NetworkMode != "none" || h.Privileged || !h.ReadonlyRootfs || h.MemorySwap != h.Memory ||
		*h.PidsLimit != 128 || h.LogConfig.Type != "none" || len(h.CapDrop) != 1 || h.CapDrop[0] != "ALL" {
		t.Fatalf("not hardened: %+v", h)
	}
	for _, c := range h.CapAdd {
		switch c {
		case "SYS_ADMIN", "NET_ADMIN", "NET_RAW", "SYS_PTRACE", "MKNOD", "SYS_MODULE", "DAC_READ_SEARCH":
			t.Fatalf("dangerous capability %s", c)
		}
	}
	if !strings.Contains(h.Tmpfs["/tmp"], "noexec") || strings.Contains(h.Tmpfs["/workspace"], "noexec") {
		t.Fatalf("tmpfs options: %+v", h.Tmpfs)
	}
	if cfg.Labels[sandbox.LabelApp] != sandbox.AppName || cfg.Labels[sandbox.LabelSession] != "s" {
		t.Fatal("labels missing")
	}
	for _, bad := range []sandbox.Spec{
		{Name: "a", Image: "i", MemoryBytes: 256 << 20, CPUs: 1, PidsLimit: 64, Privileged: true},
		{Name: "a", Image: "i", MemoryBytes: 256 << 20, CPUs: 1, PidsLimit: 64, BlockDevices: []sandbox.BlockDevice{{}}},
		{Name: "a", Image: "i", MemoryBytes: 1, CPUs: 1, PidsLimit: 64},
		{Name: "a", Image: "i", MemoryBytes: 256 << 20, CPUs: 1, PidsLimit: 0},
	} {
		if _, err := rt.BuildConfig(bad); err == nil {
			t.Errorf("spec must be refused: %+v", bad)
		}
	}
}

func frame(stream byte, s string) []byte {
	h := make([]byte, 8)
	h[0] = stream
	binary.BigEndian.PutUint32(h[4:], uint32(len(s)))
	return append(h, s...)
}

func TestDockerDemux(t *testing.T) {
	in := append(append(frame(1, "hello "), frame(2, "err ")...), frame(1, "world")...)
	var out bytes.Buffer
	tr, err := dockerapi.Demux(bytes.NewReader(in), &out, 100)
	if err != nil || tr || out.String() != "hello err world" {
		t.Fatalf("%q %v %v", out.String(), tr, err)
	}
	out.Reset()
	tr, err = dockerapi.Demux(bytes.NewReader(in), &out, 8)
	if err != nil || !tr || out.String() != "hello er" {
		t.Fatalf("truncation: %q %v %v", out.String(), tr, err)
	}
}

func TestSanitize(t *testing.T) {
	got := labops.Sanitize([]byte("ok\x1b[31mred\x1b[0m\r\n\x07bell\xff\ttab"))
	if got != "okred\nbell\uFFFD\ttab" {
		t.Fatalf("%q", got)
	}
}

func TestMetricsExposition(t *testing.T) {
	r := metrics.New()
	r.Describe("x_total", "counter", "help text")
	r.Inc("x_total", "mode", "drill")
	r.Inc("x_total", "mode", "drill")
	r.Observe("lat_seconds", 0.3)
	r.SetGauge("g", 2.5, "a", `q"uote`)
	var b bytes.Buffer
	_, _ = r.WriteTo(&b)
	out := b.String()
	for _, want := range []string{"# HELP x_total help text", `x_total{mode="drill"} 2`, `lat_seconds_bucket{le="0.5"} 1`, `lat_seconds_bucket{le="0.25"} 0`, `lat_seconds_count 1`, `g{a="q\"uote"} 2.5`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}

func TestMetricsExposeProcessHealth(t *testing.T) {
	r := metrics.New()
	rec := httptest.NewRecorder()
	r.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	out := rec.Body.String()
	// Long-running operation: leaks must be visible without a debugger.
	for _, want := range []string{"# TYPE go_goroutines gauge", "go_goroutines ", "go_memstats_heap_alloc_bytes ", "process_open_fds "} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}

func TestLoopPoolCheckAndWipe(t *testing.T) {
	dir := t.TempDir()
	sys := filepath.Join(dir, "sys")
	dev := filepath.Join(dir, "dev")
	_ = os.MkdirAll(dev, 0o755)
	mk := func(i int, holder string) {
		base := filepath.Join(sys, "block", "loop"+string(rune('0'+i)))
		_ = os.MkdirAll(filepath.Join(base, "loop"), 0o755)
		_ = os.MkdirAll(filepath.Join(base, "holders"), 0o755)
		_ = os.WriteFile(filepath.Join(base, "loop", "backing_file"), []byte("/var/lib/x.img\n"), 0o644)
		if holder != "" {
			_ = os.WriteFile(filepath.Join(base, "holders", holder), nil, 0o644)
		}
		f, _ := os.Create(filepath.Join(dev, "loop"+string(rune('0'+i))))
		_ = f.Truncate(32 << 20)
		_, _ = f.WriteAt(bytes.Repeat([]byte{0xAB}, 4096), 4096)          // md 1.2 superblock area
		_, _ = f.WriteAt(bytes.Repeat([]byte{0xCD}, 4096), (32<<20)-8192) // md 0.90/1.0 area
		f.Close()
	}
	mk(1, "")
	mk(2, "md127")
	p := &loopdev.Pool{Pattern: filepath.Join(dev, "loop%d"), SysfsRoot: sys}
	if err := p.Check(1); err != nil {
		t.Fatal(err)
	}
	if err := p.Check(2); !errors.Is(err, loopdev.ErrBusy) {
		t.Fatalf("held device must be busy, got %v", err)
	}
	if err := p.Check(3); err == nil {
		t.Fatal("unattached device must fail")
	}
	if err := p.Wipe(2); err == nil {
		t.Fatal("wipe must refuse a busy device")
	}
	if err := p.Wipe(1); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dev, "loop1"))
	if bytes.ContainsAny(b[:loopdev.WipeBytes], "\xab") || bytes.ContainsAny(b[len(b)-loopdev.WipeBytes:], "\xcd") {
		t.Fatal("metadata areas not zeroed")
	}
}

var _ = context.Background
