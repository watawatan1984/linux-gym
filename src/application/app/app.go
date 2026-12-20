// Package app contains the use cases: authentication, drill sets,
// scenarios, dictionary sandboxes, terminal attachment and housekeeping.
package app

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

// Errors returned by use cases. The HTTP layer maps them to status codes.
var (
	ErrNotFound      = errors.New("not found")
	ErrForbidden     = errors.New("forbidden")
	ErrInvalidState  = errors.New("operation not allowed in the current state")
	ErrLimitReached  = errors.New("capacity limit reached")
	ErrFeatureOff    = errors.New("feature disabled by configuration")
	ErrBadRequest    = errors.New("bad request")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrRateLimited   = errors.New("too many attempts")
	ErrSandboxFailed = errors.New("sandbox operation failed")
)

// Clock abstracts time for tests.
type Clock interface{ Now() time.Time }

// SystemClock is the real clock.
type SystemClock struct{}

// Now implements Clock.
func (SystemClock) Now() time.Time { return time.Now() }

// Metrics is the subset of the metrics registry the app uses.
type Metrics interface {
	Inc(name string, labels ...string)
	Observe(name string, seconds float64, labels ...string)
	SetGauge(name string, v float64, labels ...string)
}

// NopMetrics discards metrics.
type NopMetrics struct{}

func (NopMetrics) Inc(string, ...string)               {}
func (NopMetrics) Observe(string, float64, ...string)  {}
func (NopMetrics) SetGauge(string, float64, ...string) {}

// LoopPool prepares host loop devices for NAS scenarios.
type LoopPool interface {
	// Check returns an error if the device is in use on the host (e.g. an
	// md array or mount holds it) and must not be handed out.
	Check(index int) error
	// Wipe destroys all signatures/metadata on the device.
	Wipe(index int) error
	DevicePath(index int) string
}

// Limits are the operational limits.
type Limits struct {
	MaxActiveSessions        int
	IdleTimeout              time.Duration
	MaxLifetime              time.Duration
	DrillImage               string
	DrillMemory              int64
	DrillCPUs                float64
	DrillPids                int64
	DrillSetSize             int
	ScenarioRootDisk         int64
	AllowPrivilegedScenarios bool
	LoopIndexes              []int
	AuthIdleTTL              time.Duration
	AuthAbsoluteTTL          time.Duration
	LoginMaxFails            int
	LoginFailWindow          time.Duration
	Location                 *time.Location
	AuditRetention           time.Duration
}

// CatalogHolder allows the catalog to be swapped atomically on reload.
type CatalogHolder struct {
	p atomic.Pointer[content.Catalog]
}

// Get returns the current catalog.
func (h *CatalogHolder) Get() *content.Catalog { return h.p.Load() }

// Set replaces the catalog.
func (h *CatalogHolder) Set(c *content.Catalog) { h.p.Store(c) }

// Service bundles all use cases.
type Service struct {
	store    ports.Store
	catalog  *CatalogHolder
	drillRT  sandbox.Runtime
	scenRT   sandbox.Runtime // nil when Incus is disabled
	loops    LoopPool        // nil when NAS scenarios are unavailable
	clock    Clock
	log      *slog.Logger
	metrics  Metrics
	limits   Limits
	locks    keyedMutex
	shells   shellRegistry
	dummyPwd string
	// provisioning bounds concurrent sandbox creation (resource spikes).
	provisioning chan struct{}
}

// Deps are the constructor arguments.
type Deps struct {
	Store   ports.Store
	Catalog *CatalogHolder
	DrillRT sandbox.Runtime
	ScenRT  sandbox.Runtime
	Loops   LoopPool
	Clock   Clock
	Log     *slog.Logger
	Metrics Metrics
	Limits  Limits
}

// New builds the service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = SystemClock{}
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	if d.Metrics == nil {
		d.Metrics = NopMetrics{}
	}
	if d.Limits.DrillSetSize == 0 {
		d.Limits.DrillSetSize = 10
	}
	if d.Limits.Location == nil {
		d.Limits.Location = time.UTC
	}
	s := &Service{
		store: d.Store, catalog: d.Catalog, drillRT: d.DrillRT, scenRT: d.ScenRT, loops: d.Loops,
		clock: d.Clock, log: d.Log, metrics: d.Metrics, limits: d.Limits,
		provisioning: make(chan struct{}, 2),
	}
	s.dummyPwd = mustDummyHash()
	return s
}

// Catalog returns the current content catalog.
func (s *Service) Catalog() *content.Catalog { return s.catalog.Get() }

// ScenariosEnabled reports whether the Incus backend is configured.
func (s *Service) ScenariosEnabled() bool { return s.scenRT != nil }

func (s *Service) today() string { return s.clock.Now().In(s.limits.Location).Format("2006-01-02") }

func (s *Service) audit(ctx context.Context, actor *int64, action, target, outcome, ip string, detail map[string]any) {
	err := s.store.AppendAudit(ctx, ports.AuditEvent{At: s.clock.Now(), ActorUserID: actor, Action: action, Target: target, Outcome: outcome, IP: ip, Detail: detail})
	if err != nil {
		// Audit must never be silently lost: log loudly and count it.
		s.log.Error("audit write failed", "action", action, "target", target, "err", err)
		s.metrics.Inc("linuxgym_audit_write_failures_total")
	}
}

// keyedMutex serialises operations per key (session id).
type keyedMutex struct {
	mu sync.Mutex
	m  map[string]*sync.Mutex
}

func (k *keyedMutex) lock(key string) func() {
	k.mu.Lock()
	if k.m == nil {
		k.m = map[string]*sync.Mutex{}
	}
	l, ok := k.m[key]
	if !ok {
		l = &sync.Mutex{}
		k.m[key] = l
	}
	k.mu.Unlock()
	l.Lock()
	return l.Unlock
}

func (k *keyedMutex) forget(key string) {
	k.mu.Lock()
	delete(k.m, key)
	k.mu.Unlock()
}

// shellRegistry tracks attached terminals so they can be closed when a
// session is reset or terminated.
type shellRegistry struct {
	mu sync.Mutex
	m  map[string]map[*registeredShell]struct{}
}

type registeredShell struct {
	sandbox.Shell
	once sync.Once
	reg  *shellRegistry
	sid  string
}

func (r *registeredShell) Close() error {
	var err error
	r.once.Do(func() {
		err = r.Shell.Close()
		r.reg.remove(r.sid, r)
	})
	return err
}

func (r *shellRegistry) add(sid string, sh sandbox.Shell) *registeredShell {
	rs := &registeredShell{Shell: sh, reg: r, sid: sid}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.m == nil {
		r.m = map[string]map[*registeredShell]struct{}{}
	}
	if r.m[sid] == nil {
		r.m[sid] = map[*registeredShell]struct{}{}
	}
	r.m[sid][rs] = struct{}{}
	return rs
}

func (r *shellRegistry) remove(sid string, rs *registeredShell) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.m[sid], rs)
	if len(r.m[sid]) == 0 {
		delete(r.m, sid)
	}
}

func (r *shellRegistry) count(sid string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.m[sid])
}

func (r *shellRegistry) closeAll(sid string) {
	r.mu.Lock()
	list := make([]*registeredShell, 0, len(r.m[sid]))
	for rs := range r.m[sid] {
		list = append(list, rs)
	}
	r.mu.Unlock()
	for _, rs := range list {
		_ = rs.Close()
	}
}
