package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/labops"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

const (
	createTimeout  = 90 * time.Second
	destroyTimeout = 60 * time.Second
	// SnapshotName is the scenario restore point taken after setup.
	SnapshotName = "broken-init"
)

func (s *Service) runtimeFor(kind string) (sandbox.Runtime, error) {
	switch {
	case kind == "docker" && s.drillRT != nil:
		return s.drillRT, nil
	case kind == "incus" && s.scenRT != nil:
		return s.scenRT, nil
	}
	return nil, fmt.Errorf("%w: runtime %q unavailable", ErrFeatureOff, kind)
}

func refOf(l session.Session) sandbox.Ref { return sandbox.Ref{Name: l.InstanceName, SessionID: l.ID} }

// ownedSession loads a session and checks ownership and liveness.
func (s *Service) ownedSession(ctx context.Context, userID int64, id string, mode session.Mode) (session.Session, error) {
	l, err := s.store.LabSession(ctx, id)
	if errors.Is(err, ports.ErrNotFound) {
		return l, ErrNotFound
	}
	if err != nil {
		return l, err
	}
	if l.UserID != userID {
		// Do not reveal existence of other users' sessions.
		return session.Session{}, ErrNotFound
	}
	if mode != "" && l.Mode != mode {
		return l, fmt.Errorf("%w: session is a %s session", ErrInvalidState, l.Mode)
	}
	return l, nil
}

func requireRunning(l session.Session) error {
	if l.Status != session.StatusRunning {
		return fmt.Errorf("%w: session is %s", ErrInvalidState, l.Status)
	}
	return nil
}

// beginSession terminates the user's existing sessions (one active lab per
// learner, as specified), enforces the global capacity and inserts the new
// session in provisioning state.
func (s *Service) beginSession(ctx context.Context, userID int64, mode session.Mode, runtime, contentID string, extra func(tx ports.Store, l session.Session) error) (session.Session, error) {
	active, err := s.store.ActiveLabSessions(ctx)
	if err != nil {
		return session.Session{}, err
	}
	others := 0
	for _, l := range active {
		if l.UserID == userID {
			unlock := s.locks.lock(l.ID)
			err := s.terminate(ctx, l, session.EndReplaced)
			unlock()
			if err != nil {
				return session.Session{}, fmt.Errorf("could not stop the previous session: %w", err)
			}
			continue
		}
		others++
	}
	if others >= s.limits.MaxActiveSessions {
		s.metrics.Inc("linuxgym_capacity_rejections_total")
		return session.Session{}, ErrLimitReached
	}
	id, err := session.NewID()
	if err != nil {
		return session.Session{}, err
	}
	now := s.clock.Now()
	l := session.Session{ID: id, UserID: userID, Mode: mode, RuntimeType: runtime, InstanceName: session.InstanceNameFor(id),
		Status: session.StatusProvisioning, CurrentContentID: contentID, CreatedAt: now, LastActiveAt: now}
	err = s.store.WithTx(ctx, func(tx ports.Store) error {
		if err := tx.InsertLabSession(ctx, l); err != nil {
			return err
		}
		if extra != nil {
			return extra(tx, l)
		}
		return nil
	})
	return l, err
}

// acquireProvisionSlot bounds concurrent sandbox creation.
func (s *Service) acquireProvisionSlot(ctx context.Context) (func(), error) {
	select {
	case s.provisioning <- struct{}{}:
		return func() { <-s.provisioning }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// failSession marks a session failed and tears it down without the
// caller's context (which may already be cancelled).
func (s *Service) failSession(l session.Session, cause error) {
	ctx, cancel := context.WithTimeout(context.Background(), destroyTimeout)
	defer cancel()
	s.log.Error("session failed", "session", l.ID, "mode", l.Mode, "err", cause)
	s.metrics.Inc("linuxgym_session_failures_total", "mode", string(l.Mode))
	if l.Status != session.StatusFailed {
		if err := l.Transition(session.StatusFailed); err == nil {
			_ = s.store.UpdateLabSession(ctx, l)
		}
	}
	if err := s.terminate(ctx, l, session.EndError); err != nil {
		s.log.Error("cleanup of failed session failed; reaper will retry", "session", l.ID, "err", err)
	}
}

// terminate tears a session down. It is idempotent and safe to retry: the
// session is marked terminating before any destructive step, and only
// marked terminated after the instance is confirmed gone.
func (s *Service) terminate(ctx context.Context, l session.Session, reason session.EndReason) error {
	if l.Status == session.StatusTerminated {
		return nil
	}
	if l.Status != session.StatusTerminating {
		if err := l.Transition(session.StatusTerminating); err != nil {
			return err
		}
		if err := s.store.UpdateLabSession(ctx, l); err != nil {
			return err
		}
	}
	s.shells.closeAll(l.ID)
	rt, err := s.runtimeFor(l.RuntimeType)
	if err != nil {
		return err
	}
	dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), destroyTimeout)
	defer cancel()
	if len(l.AllocatedLoops) > 0 {
		// Release kernel holders (md arrays, mounts) created inside the
		// instance before it disappears; otherwise the loop devices stay
		// busy on the host and are quarantined by the pool.
		_, _ = rt.Exec(dctx, refOf(l), sandbox.ExecRequest{Cmd: []string{"/bin/sh", "-c", "umount -a -t ext4,xfs,btrfs 2>/dev/null; mdadm --stop --scan 2>/dev/null; true"}, Timeout: 20 * time.Second})
	}
	if err := rt.Destroy(dctx, refOf(l)); err != nil {
		return fmt.Errorf("%w: destroy %s: %v", ErrSandboxFailed, l.InstanceName, err)
	}
	if _, err := s.store.ReleaseLoops(dctx, l.ID); err != nil {
		return err
	}
	now := s.clock.Now()
	if err := l.Transition(session.StatusTerminated); err != nil {
		return err
	}
	l.EndedAt, l.EndReason, l.AllocatedLoops = &now, reason, nil
	if err := s.store.UpdateLabSession(dctx, l); err != nil {
		return err
	}
	s.locks.forget(l.ID)
	uid := l.UserID
	s.audit(dctx, &uid, "session.terminate", l.ID, "success", "", map[string]any{"mode": l.Mode, "reason": reason})
	s.metrics.Inc("linuxgym_sessions_ended_total", "mode", string(l.Mode), "reason", string(reason))
	return nil
}

// EndSession is the user-initiated session end.
func (s *Service) EndSession(ctx context.Context, userID int64, id string) error {
	unlock := s.locks.lock(id)
	defer unlock()
	l, err := s.ownedSession(ctx, userID, id, "")
	if err != nil {
		return err
	}
	return s.terminate(ctx, l, session.EndUser)
}

// ActiveSession returns the user's active session, if any.
func (s *Service) ActiveSession(ctx context.Context, userID int64) (*session.Session, error) {
	active, err := s.store.ActiveLabSessions(ctx)
	if err != nil {
		return nil, err
	}
	for i := range active {
		if active[i].UserID == userID && active[i].Status != session.StatusTerminating {
			return &active[i], nil
		}
	}
	return nil, nil
}

// touch records learner activity (used by the idle reaper).
func (s *Service) touch(ctx context.Context, id string) {
	if err := s.store.TouchLabSession(ctx, id, s.clock.Now()); err != nil {
		s.log.Warn("touch session failed", "session", id, "err", err)
	}
}

// StartSandbox starts a free-play container for the dictionary "try it" button.
func (s *Service) StartSandbox(ctx context.Context, userID int64, ip string) (session.Session, error) {
	defer s.locks.lock(userKey(userID))()
	l, err := s.beginSession(ctx, userID, session.ModeSandbox, "docker", "", nil)
	if err != nil {
		return l, err
	}
	release, err := s.acquireProvisionSlot(ctx)
	if err != nil {
		s.failSession(l, err)
		return l, err
	}
	defer release()
	if err := s.createDrillInstance(ctx, l); err != nil {
		s.failSession(l, err)
		return session.Session{}, fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), labops.CleanupTimeout+5*time.Second)
	defer cancel()
	if err := labops.ResetWorkspace(cctx, s.drillRT, refOf(l)); err != nil {
		s.failSession(l, err)
		return session.Session{}, fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	if err := l.Transition(session.StatusRunning); err != nil {
		return l, err
	}
	if err := s.store.UpdateLabSession(ctx, l); err != nil {
		return l, err
	}
	s.audit(ctx, &userID, "session.start", l.ID, "success", ip, map[string]any{"mode": l.Mode})
	s.metrics.Inc("linuxgym_sessions_started_total", "mode", string(l.Mode))
	return l, nil
}

func (s *Service) createDrillInstance(ctx context.Context, l session.Session) error {
	if s.drillRT == nil {
		return ErrFeatureOff
	}
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), createTimeout)
	defer cancel()
	start := s.clock.Now()
	_, err := s.drillRT.Create(cctx, sandbox.Spec{
		Name: l.InstanceName, SessionID: l.ID, Image: s.limits.DrillImage,
		MemoryBytes: s.limits.DrillMemory, CPUs: s.limits.DrillCPUs, PidsLimit: s.limits.DrillPids,
	})
	s.metrics.Observe("linuxgym_sandbox_create_seconds", s.clock.Now().Sub(start).Seconds(), "runtime", "docker")
	return err
}

func userKey(id int64) string { return fmt.Sprintf("user:%d", id) }

// warmUpSession labels the throwaway warm-up instance. It never matches a
// stored session, so a leftover (crash mid warm-up) is removed by Reconcile.
const warmUpSession = "warmup"

// WarmUp starts one throwaway drill instance, runs a command in it and
// removes it. The first container after a service start costs several
// seconds (cold image layers and runtime); doing it here keeps that wait
// away from the first learner. It creates no session.
func (s *Service) WarmUp(ctx context.Context) error {
	if s.drillRT == nil {
		return nil
	}
	release, err := s.acquireProvisionSlot(ctx)
	if err != nil {
		return fmt.Errorf("warm up: %w", err)
	}
	defer release()
	cctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	ref, err := s.drillRT.Create(cctx, sandbox.Spec{
		Name: session.InstanceNameFor(warmUpSession), SessionID: warmUpSession, Image: s.limits.DrillImage,
		MemoryBytes: s.limits.DrillMemory, CPUs: s.limits.DrillCPUs, PidsLimit: s.limits.DrillPids,
	})
	if err != nil {
		return fmt.Errorf("warm up: create: %w", err)
	}
	_, execErr := s.drillRT.Exec(cctx, ref, sandbox.ExecRequest{
		Cmd: sandbox.ScriptCommand(), Stdin: []byte("true\n"), Timeout: 30 * time.Second, MaxOutput: 1 << 10,
	})
	dctx, dcancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer dcancel()
	if err := s.drillRT.Destroy(dctx, ref); err != nil {
		return fmt.Errorf("warm up: remove: %w", err)
	}
	if execErr != nil {
		return fmt.Errorf("warm up: exec: %w", execErr)
	}
	return nil
}
