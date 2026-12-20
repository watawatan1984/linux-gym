package app

import (
	"context"
	"errors"
	"time"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

// ReapResult summarises one reaper pass.
type ReapResult struct {
	Terminated int
	Errors     int
}

// Reap terminates idle / over-age sessions, retries failed teardowns and
// expires login state. It is safe to run concurrently with requests.
func (s *Service) Reap(ctx context.Context) ReapResult {
	var r ReapResult
	now := s.clock.Now()
	active, err := s.store.ActiveLabSessions(ctx)
	if err != nil {
		s.log.Error("reaper: list sessions", "err", err)
		r.Errors++
		return r
	}
	counts := map[string]int{}
	for _, l := range active {
		var reason session.EndReason
		switch {
		case l.Status == session.StatusFailed || l.Status == session.StatusTerminating:
			// Interrupted or failed teardown: retry. The per-session lock
			// below serialises with a teardown that is still in progress.
			reason = session.EndError
		case l.Age(now) > s.limits.MaxLifetime:
			reason = session.EndMaxAge
		case l.IdleFor(now) > s.limits.IdleTimeout:
			reason = session.EndIdle
		}
		if reason == "" {
			counts[string(l.Mode)]++
			continue
		}
		unlock := s.locks.lock(l.ID)
		cur, err := s.store.LabSession(ctx, l.ID) // re-read under the lock
		if err == nil && cur.Status.Active() {
			err = s.terminate(ctx, cur, reason)
		}
		unlock()
		if err != nil {
			s.log.Error("reaper: terminate", "session", l.ID, "err", err)
			r.Errors++
			continue
		}
		r.Terminated++
	}
	n, errs := s.reapDeadInstances(ctx, active)
	r.Terminated += n
	r.Errors += errs
	for _, m := range []string{"drill", "scenario", "sandbox"} {
		s.metrics.SetGauge("linuxgym_active_sessions", float64(counts[m]), "mode", m)
	}
	if _, err := s.store.DeleteExpiredAuthSessions(ctx, now); err != nil {
		r.Errors++
	}
	if err := s.store.PruneLoginFailures(ctx, now.Add(-24*time.Hour)); err != nil {
		r.Errors++
	}
	return r
}

// reapDeadInstances closes running sessions whose instance is gone or
// stopped (daemon restart, host OOM killer, manual removal). Only sessions
// that were already running in the snapshot taken before listing are
// considered, so an instance created after the listing is never mistaken
// for a dead one. If a runtime cannot be listed nothing is closed.
func (s *Service) reapDeadInstances(ctx context.Context, snapshot []session.Session) (terminated, errs int) {
	for _, rt := range []sandbox.Runtime{s.drillRT, s.scenRT} {
		if rt == nil {
			continue
		}
		refs, err := rt.List(ctx)
		if err != nil {
			s.log.Warn("reaper: cannot list instances; skipping liveness check", "runtime", rt.Kind(), "err", err)
			continue
		}
		alive := map[string]bool{}
		for _, ref := range refs {
			if ref.Running {
				alive[ref.Name] = true
			}
		}
		for _, l := range snapshot {
			if l.Status != session.StatusRunning || l.RuntimeType != rt.Kind() || alive[l.InstanceName] {
				continue
			}
			unlock := s.locks.lock(l.ID)
			cur, err := s.store.LabSession(ctx, l.ID)
			// Re-check under the lock: a reset or teardown may have run.
			if err == nil && cur.Status == session.StatusRunning && cur.InstanceName == l.InstanceName {
				s.log.Warn("reaper: instance is not running; closing session", "session", l.ID, "instance", l.InstanceName)
				err = s.terminate(ctx, cur, session.EndError)
				if err == nil {
					terminated++
				}
			}
			unlock()
			if err != nil {
				s.log.Error("reaper: close dead session", "session", l.ID, "err", err)
				errs++
			}
		}
	}
	return terminated, errs
}

// RunReaper runs Reap every interval until ctx is done.
func (s *Service) RunReaper(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r := s.Reap(ctx)
			if r.Terminated > 0 || r.Errors > 0 {
				s.log.Info("reaper pass", "terminated", r.Terminated, "errors", r.Errors)
			}
		}
	}
}

// ReconcileResult summarises startup reconciliation.
type ReconcileResult struct {
	OrphanInstancesRemoved int
	SessionsClosed         int
	LoopsReleased          int
}

// Reconcile makes DB state and sandbox state agree after a crash/restart:
//   - sessions left in provisioning/resetting/terminating/failed are torn down
//   - running sessions whose instance vanished are closed
//   - labelled instances with no active session are destroyed
//   - loop allocations of closed sessions are released
func (s *Service) Reconcile(ctx context.Context) (ReconcileResult, error) {
	var res ReconcileResult
	active, err := s.store.ActiveLabSessions(ctx)
	if err != nil {
		return res, err
	}
	byID := map[string]session.Session{}
	for _, l := range active {
		byID[l.ID] = l
	}
	runtimes := []sandbox.Runtime{}
	if s.drillRT != nil {
		runtimes = append(runtimes, s.drillRT)
	}
	if s.scenRT != nil {
		runtimes = append(runtimes, s.scenRT)
	}
	present := map[string]bool{}
	var errs []error
	for _, rt := range runtimes {
		refs, err := rt.List(ctx)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, ref := range refs {
			l, ok := byID[ref.SessionID]
			if ok && ref.Running && l.InstanceName == ref.Name && l.Status == session.StatusRunning && l.RuntimeType == rt.Kind() {
				present[l.ID] = true
				continue
			}
			if err := rt.Destroy(ctx, ref); err != nil {
				errs = append(errs, err)
				continue
			}
			s.log.Warn("reconcile: removed orphan instance", "instance", ref.Name, "runtime", rt.Kind())
			res.OrphanInstancesRemoved++
		}
	}
	for _, l := range active {
		if l.Status == session.StatusRunning && present[l.ID] {
			continue
		}
		if err := s.terminate(ctx, l, session.EndReconciled); err != nil {
			errs = append(errs, err)
			continue
		}
		res.SessionsClosed++
	}
	allocs, err := s.store.AllocatedLoops(ctx)
	if err != nil {
		errs = append(errs, err)
	}
	for _, sid := range uniqueValues(allocs) {
		if l, ok := byID[sid]; ok && present[l.ID] {
			continue
		}
		n, err := s.store.ReleaseLoops(ctx, sid)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		res.LoopsReleased += len(n)
	}
	s.audit(ctx, nil, "system.reconcile", "", map[bool]string{true: "success", false: "failure"}[len(errs) == 0], "", map[string]any{
		"orphans": res.OrphanInstancesRemoved, "sessions": res.SessionsClosed, "loops": res.LoopsReleased})
	return res, errors.Join(errs...)
}

func uniqueValues(m map[int]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range m {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// PruneAudit removes audit events older than the retention period.
func (s *Service) PruneAudit(ctx context.Context) (int64, error) {
	return s.store.PruneAudit(ctx, s.clock.Now().Add(-s.limits.AuditRetention))
}
