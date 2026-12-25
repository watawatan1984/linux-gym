// Command linuxgym is the single binary for the Linux Gym (Linux Dojo)
// service: web server, migrations, content tooling and operations.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/contenttest"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/infrastructure/config"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
	"github.com/watawatan1984/linux-gym/src/infrastructure/dockerapi"
	"github.com/watawatan1984/linux-gym/src/infrastructure/incusapi"
	"github.com/watawatan1984/linux-gym/src/infrastructure/loopdev"
	"github.com/watawatan1984/linux-gym/src/infrastructure/metrics"
	"github.com/watawatan1984/linux-gym/src/infrastructure/sqlite"
	"github.com/watawatan1984/linux-gym/src/interface/httpapi"
	"github.com/watawatan1984/linux-gym/web"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `linuxgym — Linux Gym service

Usage: linuxgym <command> [flags]

Commands:
  serve               run the web service (reads LINUXGYM_* env)
  migrate             apply database migrations
  contents:validate   validate the contents directory   [-dir DIR]
  contents:test       prove every drill is gradable in a real container
                      [-dir DIR] [-image IMG] [-docker-socket PATH] [-filter SUBSTR] [-workers N]
  scenarios:test      prove every scenario end to end on Incus (start, wrong fix,
                      reset, solution, quiz) with a throw-away database
                      [-filter SUBSTR] [-include-drafts] [-v]
  bench               measure what learners wait for (start, next item, grading,
                      reset, terminal echo) on this host, or a running service
                      with -http URL; reports min/p50/p95/max, fails on leaks
  user:create NAME    create a user (password read from stdin / prompt)
                      [-admin] [-display-name TEXT] [-must-change]
  user:passwd NAME    reset a password and revoke its login sessions
  user:bootstrap-admin NAME
                      create the first administrator if none exists; the
                      password is read from stdin / prompt and must be
                      changed at the first login (deploy/install.sh)
  user:list           list accounts and their roles
  backup              write a consistent DB backup  [-dir DIR] [-keep N]
  reap                run one housekeeping pass now
  audit:prune         delete audit events older than the retention period
  doctor              check host prerequisites and configuration
  version             print the version
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "migrate":
		err = withDB(func(_ *config.Config, _ ports.Store, _ *slog.Logger) error { return nil })
	case "contents:validate":
		err = contentsValidate(args)
	case "contents:test":
		err = contentsTest(args)
	case "scenarios:test":
		err = scenariosTest(args)
	case "bench":
		err = benchCmd(args)
	case "user:create", "user:passwd", "user:bootstrap-admin":
		err = userCmd(cmd, args)
	case "user:list":
		err = userList()
	case "backup":
		err = backup(args)
	case "reap":
		err = withService(func(_ *config.Config, svc *app.Service, log *slog.Logger) error {
			r := svc.Reap(context.Background())
			log.Info("reap done", "terminated", r.Terminated, "errors", r.Errors)
			if r.Errors > 0 {
				return errors.New("reap finished with errors")
			}
			return nil
		})
	case "audit:prune":
		err = withService(func(_ *config.Config, svc *app.Service, log *slog.Logger) error {
			n, err := svc.PruneAudit(context.Background())
			log.Info("audit pruned", "deleted", n)
			return err
		})
	case "doctor":
		err = doctor()
	case "version":
		fmt.Println(version)
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func newLogger(level string) *slog.Logger {
	var l slog.Level
	_ = l.UnmarshalText([]byte(level))
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}

func openStore(cfg *config.Config, log *slog.Logger) (*sqlite.Store, func(), error) {
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o750); err != nil {
		return nil, nil, err
	}
	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	applied, err := sqlite.Migrate(ctx, db)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	for _, m := range applied {
		log.Info("migration applied", "name", m)
	}
	// The database holds password hashes and session hashes: owner-only.
	_ = os.Chmod(cfg.DBPath, 0o600)
	return sqlite.NewStore(db), func() { db.Close() }, nil
}

func withDB(fn func(*config.Config, ports.Store, *slog.Logger) error) error {
	cfg, err := config.Load(nil)
	if err != nil {
		return err
	}
	log := newLogger(cfg.LogLevel)
	st, closeDB, err := openStore(cfg, log)
	if err != nil {
		return err
	}
	defer closeDB()
	return fn(cfg, st, log)
}

func loadCatalog(dir string) (*content.Catalog, error) {
	cat, err := contentfs.Load(os.DirFS(dir))
	if err != nil {
		return nil, fmt.Errorf("contents %s: %w", dir, err)
	}
	return cat, nil
}

func syncCatalog(ctx context.Context, st ports.Store, cat *content.Catalog) (int, error) {
	var rows []ports.ContentRow
	for id, d := range cat.Drills {
		rows = append(rows, ports.ContentRow{ID: id, Mode: "drill", Category: string(d.Category), Title: d.Title, Difficulty: d.Difficulty, Status: string(d.Status), FilePath: cat.Paths[id], Hash: cat.Hashes[id]})
	}
	for id, s := range cat.Scenarios {
		rows = append(rows, ports.ContentRow{ID: id, Mode: "scenario", Category: string(s.Category), Title: s.Title, Difficulty: s.Difficulty, Status: string(s.Status), FilePath: cat.Paths[id], Hash: cat.Hashes[id]})
	}
	for _, e := range cat.Dictionary {
		rows = append(rows, ports.ContentRow{ID: e.ID, Mode: "dictionary", Category: e.Category, Title: e.Command, Status: "ready", FilePath: cat.Paths[e.ID], Hash: cat.Hashes[e.ID]})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return st.SyncContent(ctx, rows, time.Now())
}

func buildService(cfg *config.Config, st ports.Store, log *slog.Logger, m app.Metrics, cat *content.Catalog) *app.Service {
	holder := &app.CatalogHolder{}
	holder.Set(cat)
	deps := app.Deps{
		Store: st, Catalog: holder, DrillRT: dockerapi.NewRuntime(cfg.DockerSocket), Log: log, Metrics: m,
		Limits: app.Limits{
			MaxActiveSessions: cfg.MaxActiveSessions, IdleTimeout: cfg.SessionIdleTimeout, MaxLifetime: cfg.SessionMaxLifetime,
			DrillImage: cfg.DrillImage, DrillMemory: cfg.DrillMemory, DrillCPUs: cfg.DrillCPUs, DrillPids: cfg.DrillPids,
			ScenarioRootDisk: cfg.ScenarioRootDiskBytes, AllowPrivilegedScenarios: cfg.AllowPrivilegedScenarios,
			LoopIndexes: cfg.LoopIndexes(), AuthIdleTTL: cfg.AuthIdleTTL, AuthAbsoluteTTL: cfg.AuthAbsoluteTTL,
			LoginMaxFails: cfg.LoginMaxFails, LoginFailWindow: cfg.LoginFailWindow, Location: cfg.Location,
			AuditRetention: cfg.AuditRetention,
		},
	}
	if cfg.IncusEnabled {
		deps.ScenRT = incusRuntime(cfg)
		if cfg.AllowPrivilegedScenarios {
			deps.Loops = &loopdev.Pool{Pattern: cfg.LoopDevicePattern, SysfsRoot: cfg.SysfsRoot}
		}
	}
	return app.New(deps)
}

func incusRuntime(cfg *config.Config) *incusapi.Runtime {
	rt := incusapi.New(cfg.IncusSocket, cfg.IncusProject, cfg.IncusStoragePool)
	rt.AllowPrivileged = cfg.AllowPrivilegedScenarios
	return rt
}

func withService(fn func(*config.Config, *app.Service, *slog.Logger) error) error {
	return withDB(func(cfg *config.Config, st ports.Store, log *slog.Logger) error {
		cat, err := loadCatalog(cfg.ContentsDir)
		if err != nil {
			return err
		}
		return fn(cfg, buildService(cfg, st, log, app.NopMetrics{}, cat), log)
	})
}

func describeMetrics(m *metrics.Registry) {
	m.Describe("linuxgym_http_requests_total", "counter", "HTTP requests by route and status code.")
	m.Describe("linuxgym_http_request_duration_seconds", "histogram", "HTTP request latency by route.")
	m.Describe("linuxgym_sessions_started_total", "counter", "Lab sessions started by mode.")
	m.Describe("linuxgym_sessions_ended_total", "counter", "Lab sessions ended by mode and reason.")
	m.Describe("linuxgym_session_failures_total", "counter", "Lab sessions that failed during provisioning or operation.")
	m.Describe("linuxgym_active_sessions", "gauge", "Active lab sessions by mode (updated by the reaper).")
	m.Describe("linuxgym_sandbox_create_seconds", "histogram", "Time to create and start a sandbox instance.")
	m.Describe("linuxgym_drill_prepare_seconds", "histogram", "Time to reset the workspace and run a drill's setup script.")
	m.Describe("linuxgym_verify_total", "counter", "Grading runs by mode and result.")
	m.Describe("linuxgym_drill_sets_started_total", "counter", "Drill sets started by class.")
	m.Describe("linuxgym_reflex_rounds_total", "counter", "Reflex rounds started by class.")
	m.Describe("linuxgym_reflex_answers_total", "counter", "Reflex answers by verdict.")
	m.Describe("linuxgym_login_total", "counter", "Login attempts by outcome.")
	m.Describe("linuxgym_capacity_rejections_total", "counter", "Session starts refused because of the capacity limit.")
	m.Describe("linuxgym_audit_write_failures_total", "counter", "Audit events that could not be written.")
	m.Describe("linuxgym_loop_quarantined_total", "counter", "Loop devices skipped because the host still holds them.")
	m.Describe("linuxgym_terminals_opened_total", "counter", "Terminal attachments by mode.")
	m.Describe("linuxgym_build_info", "gauge", "Build information.")
}

func serve() error {
	cfg, err := config.Load(nil)
	if err != nil {
		return err
	}
	log := newLogger(cfg.LogLevel)
	for _, w := range cfg.Warnings() {
		log.Warn("configuration warning", "warning", w)
	}
	st, closeDB, err := openStore(cfg, log)
	if err != nil {
		return err
	}
	defer closeDB()
	cat, err := loadCatalog(cfg.ContentsDir)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if n, err := syncCatalog(ctx, st, cat); err != nil {
		return err
	} else {
		log.Info("contents loaded", "drills", len(cat.Drills), "reflex_cards", len(cat.Reflex), "scenarios", len(cat.Scenarios), "dictionary", len(cat.Dictionary), "changed", n)
	}
	reg := metrics.New()
	describeMetrics(reg)
	reg.SetGauge("linuxgym_build_info", 1, "version", version)
	svc := buildService(cfg, st, log, reg, cat)

	rctx, rcancel := context.WithTimeout(ctx, 2*time.Minute)
	res, err := svc.Reconcile(rctx)
	rcancel()
	log.Info("reconciled sandbox state", "orphans_removed", res.OrphanInstancesRemoved, "sessions_closed", res.SessionsClosed, "loops_released", res.LoopsReleased, "err", errString(err))

	// Not fatal: most drills still work, and docker may come up later.
	ictx, icancel := context.WithTimeout(ctx, 5*time.Second)
	if err := dockerapi.NewClient(cfg.DockerSocket).CheckDrillImage(ictx, cfg.DrillImage); err != nil {
		log.Error("drill image check failed", "err", err)
	}
	icancel()

	ready := map[string]httpapi.Readiness{
		"database": st.Ping,
		"docker":   dockerapi.NewRuntime(cfg.DockerSocket).Ping,
	}
	if cfg.IncusEnabled {
		ready["incus"] = incusapi.New(cfg.IncusSocket, cfg.IncusProject, cfg.IncusStoragePool).Ping
	}
	handler := httpapi.New(httpapi.Options{
		Service: svc, Log: log, Metrics: reg, Origin: cfg.PublicOrigin, TrustProxy: cfg.TrustProxy,
		SecureCookie: cfg.PublicOrigin.Scheme == "https", UI: web.App(), Ready: ready, Version: version,
	})
	srv := &http.Server{
		Addr: cfg.Listen, Handler: handler,
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second,
		// No WriteTimeout: terminal WebSockets are long-lived; per-write
		// deadlines are applied inside the bridge instead.
		MaxHeaderBytes: 32 << 10,
		ErrorLog:       slog.NewLogLogger(log.Handler(), slog.LevelWarn),
		BaseContext:    func(net.Listener) context.Context { return ctx },
	}
	errCh := make(chan error, 2)
	go func() {
		log.Info("listening", "addr", cfg.Listen, "origin", cfg.PublicOrigin.String(), "version", version)
		errCh <- srv.ListenAndServe()
	}()
	var msrv *http.Server
	if cfg.MetricsListen != "" {
		mux := http.NewServeMux()
		mux.Handle("GET /metrics", reg.Handler())
		msrv = &http.Server{Addr: cfg.MetricsListen, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
		go func() {
			log.Info("metrics listening", "addr", cfg.MetricsListen)
			errCh <- msrv.ListenAndServe()
		}()
	}
	go svc.RunReaper(ctx, cfg.ReaperInterval)

	select {
	case <-ctx.Done():
		log.Info("shutting down")
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}
	sctx, scancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer scancel()
	if msrv != nil {
		_ = msrv.Shutdown(sctx)
	}
	// Lab sessions intentionally survive a restart; startup reconciliation
	// reattaches to running instances and cleans up the rest.
	return srv.Shutdown(sctx)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func contentsValidate(args []string) error {
	fs := flag.NewFlagSet("contents:validate", flag.ExitOnError)
	dir := fs.String("dir", "contents", "contents directory")
	_ = fs.Parse(args)
	cat, err := loadCatalog(*dir)
	if err != nil {
		return err
	}
	ready := 0
	for _, s := range cat.Scenarios {
		if s.Status == content.StatusReady {
			ready++
		}
	}
	fmt.Printf("OK: %d drills, %d reflex cards, %d scenarios (%d ready), %d dictionary entries\n", len(cat.Drills), len(cat.Reflex), len(cat.Scenarios), ready, len(cat.Dictionary))
	return nil
}

func contentsTest(args []string) error {
	fs := flag.NewFlagSet("contents:test", flag.ExitOnError)
	dir := fs.String("dir", "contents", "contents directory")
	image := fs.String("image", envOr("LINUXGYM_DRILL_IMAGE", "linuxgym-drill:dev"), "drill image")
	sock := fs.String("docker-socket", envOr("LINUXGYM_DOCKER_SOCKET", "/var/run/docker.sock"), "docker socket")
	filter := fs.String("filter", "", "only drills whose id contains this")
	workers := fs.Int("workers", 4, "number of sandbox instances to spread the drills over (1-16)")
	_ = fs.Parse(args)
	if *workers < 1 || *workers > 16 {
		return fmt.Errorf("-workers must be 1..16")
	}
	cat, err := loadCatalog(*dir)
	if err != nil {
		return err
	}
	rt := dockerapi.NewRuntime(*sock)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()
	var refs []sandbox.Ref
	defer func() {
		dctx, dcancel := context.WithTimeout(context.Background(), time.Minute)
		defer dcancel()
		for _, ref := range refs {
			_ = rt.Destroy(dctx, ref)
		}
	}()
	for i := 0; i < *workers; i++ {
		ref, err := rt.Create(ctx, sandbox.Spec{Name: fmt.Sprintf("lg-contenttest-%d-%d", time.Now().UnixNano(), i), SessionID: "contenttest",
			Image: *image, MemoryBytes: 256 << 20, CPUs: 1, PidsLimit: 128})
		if err != nil {
			return err
		}
		refs = append(refs, ref)
	}
	failed := 0
	for _, r := range contenttest.RunDrillsOn(ctx, rt, refs, cat, *filter) {
		if r.OK {
			fmt.Printf("ok    %-28s %s\n", r.ID, r.Duration.Round(time.Millisecond))
		} else {
			failed++
			fmt.Printf("FAIL  %-28s %s\n", r.ID, r.Problem)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d drill(s) failed", failed)
	}
	return nil
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func readPassword() (string, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(os.Stderr, "Password: ")
		a, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		fmt.Fprint(os.Stderr, "Repeat:   ")
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		if string(a) != string(b) {
			return "", errors.New("passwords do not match")
		}
		return string(a), nil
	}
	line, err := bufio.NewReader(io.LimitReader(os.Stdin, 4096)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func userCmd(cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	admin := fs.Bool("admin", false, "create an administrator (user:create)")
	display := fs.String("display-name", "", "display name (user:create)")
	mustChange := fs.Bool("must-change", false, "require a password change at the first login (user:create)")
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: linuxgym %s [flags] NAME", cmd)
	}
	name := fs.Arg(0)
	ctx := context.Background()
	return withService(func(_ *config.Config, svc *app.Service, log *slog.Logger) error {
		if cmd == "user:bootstrap-admin" {
			has, err := svc.HasAdmin(ctx)
			if err != nil {
				return err
			}
			if has {
				log.Info("an administrator already exists; nothing to do")
				return nil
			}
		}
		pw, err := readPassword()
		if err != nil {
			return err
		}
		switch cmd {
		case "user:create", "user:bootstrap-admin":
			in := app.NewUser{Username: name, DisplayName: *display, Password: pw, Role: ports.RoleUser, MustChangePassword: *mustChange}
			if *admin || cmd == "user:bootstrap-admin" {
				in.Role = ports.RoleAdmin
			}
			if cmd == "user:bootstrap-admin" {
				in.MustChangePassword = true
			}
			id, err := svc.CreateUserWith(ctx, in)
			if err == nil {
				log.Info("user created", "id", id, "username", name, "role", in.Role, "must_change_password", in.MustChangePassword)
			}
			return err
		}
		err = svc.SetPassword(ctx, name, pw)
		if err == nil {
			log.Info("password reset; all login sessions revoked", "username", name)
		}
		return err
	})
}

func userList() error {
	return withService(func(_ *config.Config, svc *app.Service, _ *slog.Logger) error {
		list, err := svc.ListAllUsers(context.Background())
		if err != nil {
			return err
		}
		fmt.Printf("%-5s %-32s %-6s %-8s %s\n", "ID", "USERNAME", "ROLE", "STATE", "DISPLAY NAME")
		for _, u := range list {
			state := "active"
			if u.Disabled {
				state = "disabled"
			} else if u.MustChangePassword {
				state = "new-pw"
			}
			fmt.Printf("%-5d %-32s %-6s %-8s %s\n", u.ID, u.Username, u.Role, state, u.DisplayName)
		}
		return nil
	})
}

func backup(args []string) error {
	fs := flag.NewFlagSet("backup", flag.ExitOnError)
	dir := fs.String("dir", "", "backup directory (default LINUXGYM_BACKUP_DIR)")
	keep := fs.Int("keep", 14, "number of backups to keep")
	_ = fs.Parse(args)
	cfg, err := config.Load(nil)
	if err != nil {
		return err
	}
	if *dir == "" {
		*dir = cfg.BackupDir
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		return err
	}
	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := context.Background()
	dst := filepath.Join(*dir, "linuxgym-"+time.Now().UTC().Format("20060102T150405Z")+".db")
	if err := sqlite.Backup(ctx, db, dst); err != nil {
		return err
	}
	_ = os.Chmod(dst, 0o600)
	bdb, err := sqlite.Open(dst)
	if err != nil {
		return fmt.Errorf("backup written but cannot be opened: %w", err)
	}
	if err := sqlite.IntegrityCheck(ctx, bdb); err != nil {
		bdb.Close()
		return fmt.Errorf("backup %s failed integrity check: %w", dst, err)
	}
	bdb.Close()
	for _, ext := range []string{"-wal", "-shm"} {
		_ = os.Remove(dst + ext)
	}
	fmt.Println("backup ok:", dst)
	matches, _ := filepath.Glob(filepath.Join(*dir, "linuxgym-*.db"))
	sort.Strings(matches)
	for len(matches) > *keep {
		_ = os.Remove(matches[0])
		matches = matches[1:]
	}
	return nil
}
