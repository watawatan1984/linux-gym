package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/bench"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/infrastructure/config"
	"github.com/watawatan1984/linux-gym/src/infrastructure/dockerapi"
)

type benchReport struct {
	Host    map[string]string `json:"host"`
	Started time.Time         `json:"started"`
	Stats   []bench.Stat      `json:"stats"`
	Health  []benchHealth     `json:"health,omitempty"`
	Notes   []string          `json:"notes,omitempty"`
}

type benchHealth struct {
	When string `json:"when"`
	bench.Health
}

// benchCmd measures learner-visible waits on this host (see package bench).
// Drill and scenario runs use a throw-away database; -http measures a
// running service over HTTP instead.
func benchCmd(args []string) error {
	fs := flag.NewFlagSet("bench", flag.ExitOnError)
	drillRounds := fs.Int("drill-rounds", 5, "drill sets to run one after another")
	conc := fs.Int("concurrency", 3, "learners starting drill sets at the same moment (0 = skip)")
	echoes := fs.Int("echoes", 20, "keystroke echoes measured per terminal")
	skips := fs.Int("skips", 3, "item transitions (skip) per drill set")
	longRounds := fs.Int("long-rounds", 0, "extra drill sets for the long-run leak check (0 = skip)")
	scen := fs.String("scenarios", "", "comma-separated scenario ids to measure on Incus (empty = none)")
	scenRounds := fs.Int("scenario-rounds", 2, "rounds per scenario")
	httpURL := fs.String("http", "", "measure a running service at this base URL instead (password from LINUXGYM_BENCH_PASSWORD)")
	httpUser := fs.String("user", "", "user for -http")
	httpReq := fs.Int("requests", 300, "requests per endpoint for -http")
	httpConc := fs.Int("http-concurrency", 10, "concurrent clients for -http")
	jsonOut := fs.String("json", "", "write the report as JSON to this file")
	mdOut := fs.String("markdown", "", "append the report as a Markdown table to this file (e.g. $GITHUB_STEP_SUMMARY)")
	title := fs.String("title", "", "title for the Markdown report")
	_ = fs.Parse(args)

	rep := benchReport{Host: hostInfo(), Started: time.Now().UTC()}
	rec := bench.NewRecorder()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	if *httpURL != "" {
		pw := os.Getenv("LINUXGYM_BENCH_PASSWORD")
		if *httpUser == "" || pw == "" {
			return errors.New("-http needs -user and LINUXGYM_BENCH_PASSWORD")
		}
		if err := bench.HTTP(ctx, rec, bench.HTTPTarget{BaseURL: *httpURL, Username: *httpUser, Password: pw}, *httpReq, *httpConc); err != nil {
			return err
		}
		rep.Notes = append(rep.Notes, fmt.Sprintf("%d requests per endpoint, %d concurrent clients, against %s", *httpReq, *httpConc, *httpURL))
		rep.Stats = rec.Stats()
		return writeBench(rep, *jsonOut, *mdOut, *title)
	}

	cfg, err := config.Load(nil)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "linuxgym-bench-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	cfg.DBPath = filepath.Join(tmp, "bench.db")
	if need := *conc + 1; cfg.MaxActiveSessions < need {
		cfg.MaxActiveSessions = need
	}
	log := newLogger("warn")
	st, closeDB, err := openStore(cfg, log)
	if err != nil {
		return err
	}
	defer closeDB()
	cat, err := loadCatalog(cfg.ContentsDir)
	if err != nil {
		return err
	}
	svc := buildService(cfg, st, log, app.NopMetrics{}, cat)
	n := *conc
	if n < 1 {
		n = 1
	}
	users := make([]ports.User, 0, n)
	for i := 0; i < n; i++ {
		pw := make([]byte, 24)
		_, _ = rand.Read(pw)
		uid, err := svc.CreateUser(ctx, fmt.Sprintf("bench%d", i), hex.EncodeToString(pw))
		if err != nil {
			return err
		}
		u, err := st.UserByID(ctx, uid)
		if err != nil {
			return err
		}
		users = append(users, u)
	}
	drt := dockerapi.NewRuntime(cfg.DockerSocket)
	var srt sandbox.Runtime
	if cfg.IncusEnabled {
		srt = incusRuntime(cfg)
	}
	rep.Health = append(rep.Health, benchHealth{"start", bench.Snapshot(ctx, drt, srt)})

	for i := 0; i < *drillRounds; i++ {
		if err := bench.DrillRound(ctx, rec, svc, drt, cat, users[0], "drill", *echoes, *skips); err != nil {
			return fmt.Errorf("drill round %d: %w", i+1, err)
		}
	}
	if *conc > 0 {
		p := fmt.Sprintf("drill.concurrent%d", *conc)
		bench.Concurrent(users, func(_ int, u ports.User) {
			_ = bench.DrillRound(ctx, rec, svc, drt, cat, u, p, 5, 1)
		})
	}
	if *scen != "" {
		if srt == nil {
			return errors.New("-scenarios needs LINUXGYM_INCUS_ENABLED=true")
		}
		for _, id := range strings.Split(*scen, ",") {
			id = strings.TrimSpace(id)
			for r := 0; r < *scenRounds; r++ {
				if err := bench.ScenarioRound(ctx, rec, svc, users[0], id, *echoes); err != nil {
					return fmt.Errorf("scenario %s round %d: %w", id, r+1, err)
				}
			}
		}
	}
	rep.Health = append(rep.Health, benchHealth{"after measured runs", bench.Snapshot(ctx, drt, srt)})
	if *longRounds > 0 {
		for i := 0; i < *longRounds; i++ {
			if err := bench.DrillRound(ctx, rec, svc, drt, cat, users[0], "drill.long", 3, 2); err != nil {
				return fmt.Errorf("long-run round %d: %w", i+1, err)
			}
		}
		rep.Health = append(rep.Health, benchHealth{fmt.Sprintf("after %d more drill sets", *longRounds), bench.Snapshot(ctx, drt, srt)})
	}
	rep.Stats = rec.Stats()
	if err := writeBench(rep, *jsonOut, *mdOut, *title); err != nil {
		return err
	}
	return benchVerdict(rep)
}

// benchVerdict fails the run when an operation errored or resources leaked
// (the numbers themselves are reported, not judged: no target was set).
func benchVerdict(rep benchReport) error {
	var probs []string
	for _, s := range rep.Stats {
		if s.Errors > 0 {
			probs = append(probs, fmt.Sprintf("%s: %d error(s), first: %s", s.Name, s.Errors, s.FirstError))
		}
	}
	if len(rep.Health) >= 2 {
		first, last := rep.Health[0], rep.Health[len(rep.Health)-1]
		if last.Instances > first.Instances {
			probs = append(probs, fmt.Sprintf("%d sandbox instance(s) left behind", last.Instances-first.Instances))
		}
		if last.Goroutines > first.Goroutines+20 {
			probs = append(probs, fmt.Sprintf("goroutines grew from %d to %d", first.Goroutines, last.Goroutines))
		}
		if last.OpenFDs > first.OpenFDs+20 {
			probs = append(probs, fmt.Sprintf("open file descriptors grew from %d to %d", first.OpenFDs, last.OpenFDs))
		}
	}
	if len(probs) > 0 {
		return errors.New("benchmark found problems:\n  - " + strings.Join(probs, "\n  - "))
	}
	return nil
}

func hostInfo() map[string]string {
	h := map[string]string{"goarch": runtime.GOARCH, "cpus": fmt.Sprint(runtime.NumCPU())}
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if k, v, ok := strings.Cut(l, ":"); ok {
				k = strings.TrimSpace(k)
				if (k == "model name" || k == "CPU part" || k == "Hardware") && h["cpu"] == "" {
					h["cpu"] = strings.TrimSpace(v)
				}
			}
		}
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		if l, _, ok := strings.Cut(string(b), "\n"); ok {
			h["mem"] = strings.Join(strings.Fields(l)[1:], " ")
		}
	}
	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		h["kernel"] = strings.TrimSpace(string(b))
	}
	return h
}

func writeBench(rep benchReport, jsonPath, mdPath, title string) error {
	fmt.Printf("host: %s %s, %s CPUs, %s, kernel %s\n", rep.Host["goarch"], rep.Host["cpu"], rep.Host["cpus"], rep.Host["mem"], rep.Host["kernel"])
	fmt.Printf("%-44s %5s %4s %9s %9s %9s %9s\n", "operation", "n", "err", "min ms", "p50 ms", "p95 ms", "max ms")
	for _, s := range rep.Stats {
		fmt.Printf("%-44s %5d %4d %9.1f %9.1f %9.1f %9.1f\n", s.Name, s.N, s.Errors, s.MinMS, s.P50MS, s.P95MS, s.MaxMS)
	}
	for _, h := range rep.Health {
		fmt.Printf("health %-28s goroutines=%d heap=%dMB fds=%d instances=%d\n", h.When+":", h.Goroutines, h.HeapMB, h.OpenFDs, h.Instances)
	}
	if jsonPath != "" {
		b, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(jsonPath, b, 0o644); err != nil {
			return err
		}
	}
	if mdPath != "" {
		f, err := os.OpenFile(mdPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		if title == "" {
			title = "linux-gym bench"
		}
		fmt.Fprintf(f, "### %s\n\n%s / %s / %s CPUs / %s / kernel %s\n\n", title, rep.Host["goarch"], rep.Host["cpu"], rep.Host["cpus"], rep.Host["mem"], rep.Host["kernel"])
		fmt.Fprintln(f, "| 操作 | 回数 | 失敗 | 最小 ms | p50 ms | p95 ms | 最大 ms |")
		fmt.Fprintln(f, "|---|---:|---:|---:|---:|---:|---:|")
		for _, s := range rep.Stats {
			fmt.Fprintf(f, "| %s | %d | %d | %.1f | %.1f | %.1f | %.1f |\n", s.Name, s.N, s.Errors, s.MinMS, s.P50MS, s.P95MS, s.MaxMS)
		}
		for _, h := range rep.Health {
			fmt.Fprintf(f, "\n- %s: goroutines %d, heap %d MB, fds %d, instances %d", h.When, h.Goroutines, h.HeapMB, h.OpenFDs, h.Instances)
		}
		for _, n := range rep.Notes {
			fmt.Fprintf(f, "\n- %s", n)
		}
		fmt.Fprint(f, "\n\n")
	}
	return nil
}
