// Package bench measures what a learner waits for: starting a drill set or
// a scenario, moving to the next item, grading, resetting, opening a
// terminal and the keystroke echo. It drives the real application service
// (the same code path as the web UI) against real Docker / Incus, so the
// numbers include container start-up, scripts and database writes.
package bench

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/labops"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

// Stat summarises one measured operation.
type Stat struct {
	Name   string  `json:"name"`
	N      int     `json:"n"`
	Errors int     `json:"errors"`
	MinMS  float64 `json:"min_ms"`
	P50MS  float64 `json:"p50_ms"`
	P95MS  float64 `json:"p95_ms"`
	MaxMS  float64 `json:"max_ms"`
	// FirstError is the first failure seen, for the report.
	FirstError string `json:"first_error,omitempty"`
}

// Recorder collects samples per operation name; safe for concurrent use.
type Recorder struct {
	mu      sync.Mutex
	order   []string
	samples map[string][]time.Duration
	errs    map[string]int
	first   map[string]string
}

// NewRecorder returns an empty recorder.
func NewRecorder() *Recorder {
	return &Recorder{samples: map[string][]time.Duration{}, errs: map[string]int{}, first: map[string]string{}}
}

func (r *Recorder) seen(name string) {
	if _, ok := r.samples[name]; !ok {
		r.samples[name] = nil
		r.order = append(r.order, name)
	}
}

// Add records one sample.
func (r *Recorder) Add(name string, d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen(name)
	r.samples[name] = append(r.samples[name], d)
}

// Fail records a failed attempt.
func (r *Recorder) Fail(name string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen(name)
	r.errs[name]++
	if _, ok := r.first[name]; !ok {
		r.first[name] = err.Error()
	}
}

// Time runs fn and records its duration (or its error) under name.
func (r *Recorder) Time(name string, fn func() error) error {
	t := time.Now()
	err := fn()
	if err != nil {
		r.Fail(name, err)
		return err
	}
	r.Add(name, time.Since(t))
	return nil
}

// Stats returns the summaries in first-seen order.
func (r *Recorder) Stats() []Stat {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Stat, 0, len(r.order))
	for _, name := range r.order {
		s := Summarize(name, r.samples[name])
		s.Errors, s.FirstError = r.errs[name], r.first[name]
		out = append(out, s)
	}
	return out
}

// Summarize computes min / p50 / p95 / max (nearest-rank percentiles).
func Summarize(name string, d []time.Duration) Stat {
	s := Stat{Name: name, N: len(d)}
	if len(d) == 0 {
		return s
	}
	v := append([]time.Duration(nil), d...)
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	ms := func(x time.Duration) float64 { return math.Round(float64(x)/float64(time.Millisecond)*10) / 10 }
	rank := func(p float64) time.Duration {
		i := int(math.Ceil(p*float64(len(v)))) - 1
		if i < 0 {
			i = 0
		}
		return v[i]
	}
	s.MinMS, s.P50MS, s.P95MS, s.MaxMS = ms(v[0]), ms(rank(0.50)), ms(rank(0.95)), ms(v[len(v)-1])
	return s
}

// Health is a snapshot of process resources, to spot leaks over long runs.
type Health struct {
	Goroutines int    `json:"goroutines"`
	HeapMB     uint64 `json:"heap_mb"`
	OpenFDs    int    `json:"open_fds"`
	Instances  int    `json:"instances"`
}

// Snapshot measures the current process (after a GC) and the instances the
// runtime still holds for this app.
func Snapshot(ctx context.Context, rts ...sandbox.Runtime) Health {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	h := Health{Goroutines: runtime.NumGoroutine(), HeapMB: m.HeapAlloc >> 20}
	if ents, err := os.ReadDir("/proc/self/fd"); err == nil {
		h.OpenFDs = len(ents)
	}
	for _, rt := range rts {
		if rt == nil {
			continue
		}
		if refs, err := rt.List(ctx); err == nil {
			h.Instances += len(refs)
		}
	}
	return h
}

// Service is the subset of *app.Service the benchmark drives.
type Service interface {
	StartDrillSet(ctx context.Context, user ports.User, level, ip string) (app.DrillView, error)
	VerifyDrill(ctx context.Context, user ports.User, id, ip string) (app.VerifyResult, error)
	SkipDrill(ctx context.Context, user ports.User, id, ip string) (app.DrillView, error)
	ResetDrill(ctx context.Context, user ports.User, id, ip string) (app.DrillView, error)
	OpenTerminal(ctx context.Context, user ports.User, id string, cols, rows uint16, ip string) (sandbox.Shell, error)
	EndSession(ctx context.Context, userID int64, id string) error
	StartScenario(ctx context.Context, user ports.User, contentID, ip string) (app.ScenarioView, error)
	VerifyScenario(ctx context.Context, user ports.User, id, ip string) (app.VerifyResult, app.ScenarioView, error)
	ResetScenario(ctx context.Context, user ports.User, id, ip string) (app.ScenarioView, error)
}

func ref(sid string) sandbox.Ref {
	return sandbox.Ref{Name: session.InstanceNameFor(sid), SessionID: sid}
}

// terminal opens a learner terminal and measures the keystroke echo: the
// time from writing a short command to reading its output back through the
// PTY (what a learner feels when typing).
func terminal(ctx context.Context, rec *Recorder, svc Service, user ports.User, sid, prefix string, echoes int) {
	var sh sandbox.Shell
	if err := rec.Time(prefix+".terminal_open", func() error {
		var err error
		sh, err = svc.OpenTerminal(ctx, user, sid, 120, 40, "bench")
		return err
	}); err != nil {
		return
	}
	defer sh.Close()
	if echoes == 0 {
		return
	}
	out := &lineReader{r: sh}
	// Let the shell print its prompt first.
	_ = out.waitFor([]byte("$ "), 10*time.Second)
	for i := 0; i < echoes; i++ {
		tok := fmt.Sprintf("lgbench%d_%d", i, time.Now().UnixNano()%100000)
		// The command prints the token with a suffix the echoed input does
		// not contain, so we time the shell's output, not the tty echo.
		_ = rec.Time(prefix+".keystroke_echo", func() error {
			if _, err := io.WriteString(sh, "echo "+tok+"$((1+1))\r"); err != nil {
				return err
			}
			return out.waitFor([]byte(tok+"2"), 10*time.Second)
		})
	}
}

// lineReader reads a shell's output in the background so waits can time out.
type lineReader struct {
	r    io.Reader
	once sync.Once
	mu   sync.Mutex
	buf  bytes.Buffer
	cond chan struct{}
	err  error
}

func (l *lineReader) start() {
	l.cond = make(chan struct{}, 1)
	go func() {
		b := make([]byte, 4096)
		for {
			n, err := l.r.Read(b)
			l.mu.Lock()
			l.buf.Write(b[:n])
			if err != nil {
				l.err = err
			}
			l.mu.Unlock()
			select {
			case l.cond <- struct{}{}:
			default:
			}
			if err != nil {
				return
			}
		}
	}()
}

func (l *lineReader) waitFor(tok []byte, d time.Duration) error {
	l.once.Do(l.start)
	deadline := time.NewTimer(d)
	defer deadline.Stop()
	for {
		l.mu.Lock()
		i := bytes.Index(l.buf.Bytes(), tok)
		if i >= 0 {
			l.buf.Next(i + len(tok))
			l.mu.Unlock()
			return nil
		}
		err := l.err
		l.mu.Unlock()
		if err != nil {
			return err
		}
		select {
		case <-l.cond:
		case <-deadline.C:
			return fmt.Errorf("no %q within %s", tok, d)
		}
	}
}

// DrillRound runs one drill set the way a learner does and records every
// wait: start the set, open the terminal and type, grade a wrong state,
// solve and grade (this includes moving to the next item), skip, reset and
// end the set.
func DrillRound(ctx context.Context, rec *Recorder, svc Service, rt sandbox.Runtime, cat *content.Catalog, user ports.User, prefix string, echoes, skips int) error {
	var v app.DrillView
	if err := rec.Time(prefix+".start_set", func() error {
		var err error
		v, err = svc.StartDrillSet(ctx, user, "", "bench")
		return err
	}); err != nil {
		return err
	}
	sid := v.SessionID
	defer func() {
		_ = rec.Time(prefix+".end_set", func() error { return svc.EndSession(context.WithoutCancel(ctx), user.ID, sid) })
	}()
	terminal(ctx, rec, svc, user, sid, prefix, echoes)
	_ = rec.Time(prefix+".verify_fail", func() error {
		r, err := svc.VerifyDrill(ctx, user, sid, "bench")
		if err == nil && r.Passed {
			err = fmt.Errorf("verify passed before solving %s", v.Item.ID)
		}
		return err
	})
	if v.Item != nil {
		if d, ok := cat.Drills[v.Item.ID]; ok && d.SolutionScript != "" {
			if err := labops.MustRun(ctx, rt, ref(sid), "solution", d.SolutionScript, time.Minute); err != nil {
				rec.Fail(prefix+".verify_pass_next", err)
			} else {
				_ = rec.Time(prefix+".verify_pass_next", func() error {
					r, err := svc.VerifyDrill(ctx, user, sid, "bench")
					if err == nil && !r.Passed {
						err = fmt.Errorf("model answer not accepted for %s: %s", v.Item.ID, strings.TrimSpace(r.Output))
					}
					return err
				})
			}
		}
	}
	for i := 0; i < skips; i++ {
		if rec.Time(prefix+".skip_next", func() error { _, err := svc.SkipDrill(ctx, user, sid, "bench"); return err }) != nil {
			break
		}
	}
	_ = rec.Time(prefix+".reset", func() error { _, err := svc.ResetDrill(ctx, user, sid, "bench"); return err })
	return nil
}

// ScenarioRound starts one scenario and records start (create + boot +
// setup + snapshot), terminal, grading, reset (restore + boot) and end.
func ScenarioRound(ctx context.Context, rec *Recorder, svc Service, user ports.User, id string, echoes int) error {
	p := "scenario." + id
	var v app.ScenarioView
	if err := rec.Time(p+".start", func() error {
		var err error
		v, err = svc.StartScenario(ctx, user, id, "bench")
		return err
	}); err != nil {
		return err
	}
	sid := v.SessionID
	defer func() {
		_ = rec.Time(p+".end", func() error { return svc.EndSession(context.WithoutCancel(ctx), user.ID, sid) })
	}()
	terminal(ctx, rec, svc, user, sid, p, echoes)
	_ = rec.Time(p+".verify", func() error { _, _, err := svc.VerifyScenario(ctx, user, sid, "bench"); return err })
	_ = rec.Time(p+".reset", func() error { _, err := svc.ResetScenario(ctx, user, sid, "bench"); return err })
	_ = rec.Time(p+".verify_after_reset", func() error { _, _, err := svc.VerifyScenario(ctx, user, sid, "bench"); return err })
	return nil
}

// Concurrent runs fn for n users at the same time and waits for all.
func Concurrent(users []ports.User, fn func(i int, u ports.User)) {
	var wg sync.WaitGroup
	for i, u := range users {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn(i, u)
		}()
	}
	wg.Wait()
}
