package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/labops"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

const (
	scenarioSetupTimeout  = 5 * time.Minute
	scenarioVerifyTimeout = 2 * time.Minute
)

// ScenarioSummary is a list entry.
type ScenarioSummary struct {
	ID             string `json:"id"`
	Category       string `json:"category"`
	Title          string `json:"title"`
	Difficulty     int    `json:"difficulty"`
	Available      bool   `json:"available"`
	GuideAvailable bool   `json:"guide_available"`
	// Reason explains why a scenario cannot be started on this host.
	Reason     string `json:"reason,omitempty"`
	Status     string `json:"status"`
	ClearCount int    `json:"clear_count"`
}

// ScenarioView is the learner-safe view of a running scenario.
type ScenarioView struct {
	SessionID    string             `json:"session_id"`
	Status       string             `json:"status"`
	Mode         string             `json:"mode"`
	ID           string             `json:"id"`
	Title        string             `json:"title"`
	Category     string             `json:"category"`
	Difficulty   int                `json:"difficulty"`
	Description  string             `json:"description"`
	Objectives   []string           `json:"objectives"`
	RelatedDocs  []string           `json:"related_docs"`
	Hints        []content.Hint     `json:"hints"`
	MaxHintLevel int                `json:"max_hint_level"`
	Verified     bool               `json:"verified"`
	Quiz         *QuizView          `json:"quiz,omitempty"`
	Guide        *ScenarioGuideView `json:"guide,omitempty"`
}

// QuizView hides the answer.
type QuizView struct {
	Question string   `json:"question"`
	Choices  []string `json:"choices"`
}

// QuizResult is the quiz outcome.
type QuizResult struct {
	Correct      bool   `json:"correct"`
	CorrectIndex int    `json:"correct_index"`
	Explanation  string `json:"explanation"`
}

func (s *Service) scenarioAvailability(sc *content.Scenario) (bool, string) {
	switch {
	case sc.Runtime.Type == content.RuntimeIncus && s.scenRT == nil:
		return false, "Incus backend is not enabled on this host"
	case sc.Runtime.Privileged && !s.limits.AllowPrivilegedScenarios:
		return false, "privileged scenarios are disabled by the operator (ADR-0005)"
	case sc.Runtime.BlockDevices.Count > 0 && s.loops == nil:
		return false, "loop device pool is not configured"
	}
	return true, ""
}

// ListScenarios returns ready scenarios with the user's status.
func (s *Service) ListScenarios(ctx context.Context, userID int64) ([]ScenarioSummary, error) {
	comps, err := s.store.ScenarioCompletions(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []ScenarioSummary
	for _, sc := range s.catalog.Get().Scenarios {
		if sc.Status != content.StatusReady {
			continue
		}
		ok, why := s.scenarioAvailability(sc)
		c := comps[sc.ID]
		out = append(out, ScenarioSummary{ID: sc.ID, Category: string(sc.Category), Title: sc.Title, Difficulty: sc.Difficulty,
			Available: ok, GuideAvailable: ok && hasScenarioGuide(sc), Reason: why, Status: c.Status, ClearCount: c.ClearCount})
	}
	sortScenarios(out)
	return out, nil
}

func sortScenarios(v []ScenarioSummary) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j].ID < v[j-1].ID; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

// StartScenario provisions an Incus instance for a scenario.
func (s *Service) StartScenario(ctx context.Context, user ports.User, contentID, ip string) (ScenarioView, error) {
	return s.StartScenarioWithMode(ctx, user, contentID, ScenarioModeNormal, ip)
}

// StartScenarioWithMode starts a scenario with the selected learning mode.
func (s *Service) StartScenarioWithMode(ctx context.Context, user ports.User, contentID, mode, ip string) (ScenarioView, error) {
	if mode != ScenarioModeNormal && mode != ScenarioModeGuide {
		return ScenarioView{}, fmt.Errorf("%w: invalid scenario mode", ErrBadRequest)
	}
	defer s.locks.lock(userKey(user.ID))()
	sc, err := s.catalog.Get().Scenario(contentID)
	if err != nil {
		return ScenarioView{}, ErrNotFound
	}
	if ok, why := s.scenarioAvailability(sc); !ok {
		s.audit(ctx, &user.ID, "scenario.start", sc.ID, "denied", ip, map[string]any{"reason": why})
		return ScenarioView{}, fmt.Errorf("%w: %s", ErrFeatureOff, why)
	}
	if mode == ScenarioModeGuide && !hasScenarioGuide(sc) {
		return ScenarioView{}, fmt.Errorf("%w: this scenario has no guide", ErrFeatureOff)
	}
	now := s.clock.Now()
	l, err := s.beginSession(ctx, user.ID, session.ModeScenario, string(sc.Runtime.Type), sc.ID, func(tx ports.Store, l session.Session) error {
		return tx.InsertScenarioRun(ctx, ports.ScenarioRun{SessionID: l.ID, ContentID: sc.ID, Mode: mode, StartedAt: now})
	})
	if err != nil {
		return ScenarioView{}, err
	}
	defer s.locks.lock(l.ID)()
	release, err := s.acquireProvisionSlot(ctx)
	if err != nil {
		s.failSession(l, err)
		return ScenarioView{}, err
	}
	defer release()
	if err := s.provisionScenario(ctx, &l, sc); err != nil {
		s.failSession(l, err)
		return ScenarioView{}, err
	}
	if err := l.Transition(session.StatusRunning); err != nil {
		return ScenarioView{}, err
	}
	if err := s.store.UpdateLabSession(ctx, l); err != nil {
		return ScenarioView{}, err
	}
	s.audit(ctx, &user.ID, "session.start", l.ID, "success", ip, map[string]any{"mode": "scenario", "scenario": sc.ID, "loops": l.AllocatedLoops})
	s.metrics.Inc("linuxgym_sessions_started_total", "mode", "scenario")
	return s.ScenarioState(ctx, user, l.ID)
}

// provisionScenario allocates devices, creates the instance, runs setup and
// takes the restore snapshot. It is also used for a full reset.
func (s *Service) provisionScenario(ctx context.Context, l *session.Session, sc *content.Scenario) error {
	rt, err := s.runtimeFor(string(sc.Runtime.Type))
	if err != nil {
		return err
	}
	pctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), createTimeout+scenarioSetupTimeout)
	defer cancel()
	var devs []sandbox.BlockDevice
	if n := sc.Runtime.BlockDevices.Count; n > 0 {
		var candidates []int
		for _, i := range s.limits.LoopIndexes {
			if err := s.loops.Check(i); err != nil {
				s.log.Warn("loop device quarantined", "loop", i, "err", err)
				s.metrics.Inc("linuxgym_loop_quarantined_total")
				continue
			}
			candidates = append(candidates, i)
		}
		got, err := s.store.AllocateLoops(pctx, l.ID, candidates, n, s.clock.Now())
		if err != nil {
			return fmt.Errorf("%w: %v", ErrLimitReached, err)
		}
		l.AllocatedLoops = got
		if err := s.store.UpdateLabSession(pctx, *l); err != nil {
			return err
		}
		for k, i := range got {
			if err := s.loops.Wipe(i); err != nil {
				return fmt.Errorf("wipe loop%d: %w", i, err)
			}
			devs = append(devs, sandbox.BlockDevice{HostPath: s.loops.DevicePath(i), GuestPath: fmt.Sprintf("/dev/xvd%c", 'a'+k)})
		}
	}
	mem, err := parseLimitBytes(sc.Runtime.Limits.Memory, 512<<20)
	if err != nil {
		return err
	}
	cpus := 2.0
	if sc.Runtime.Limits.CPU != "" {
		if _, err := fmt.Sscanf(sc.Runtime.Limits.CPU, "%g", &cpus); err != nil || cpus <= 0 || cpus > 8 {
			return fmt.Errorf("bad cpu limit %q", sc.Runtime.Limits.CPU)
		}
	}
	start := s.clock.Now()
	if _, err := rt.Create(pctx, sandbox.Spec{Name: l.InstanceName, SessionID: l.ID, Image: sc.Runtime.BaseImage,
		MemoryBytes: mem, CPUs: cpus, PidsLimit: 512, DiskBytes: s.limits.ScenarioRootDisk,
		Privileged: sc.Runtime.Privileged, BlockDevices: devs}); err != nil {
		return fmt.Errorf("%w: create: %v", ErrSandboxFailed, err)
	}
	s.metrics.Observe("linuxgym_sandbox_create_seconds", s.clock.Now().Sub(start).Seconds(), "runtime", rt.Kind())
	if err := labops.MustRun(pctx, rt, refOf(*l), "setup.sh", sc.SetupScript, scenarioSetupTimeout); err != nil {
		return fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	if len(devs) == 0 {
		if err := rt.Snapshot(pctx, refOf(*l), SnapshotName); err != nil && !errors.Is(err, sandbox.ErrUnsupported) {
			return fmt.Errorf("%w: snapshot: %v", ErrSandboxFailed, err)
		}
	}
	return nil
}

func parseLimitBytes(v string, def int64) (int64, error) {
	if v == "" {
		return def, nil
	}
	var n int64
	var unit string
	if _, err := fmt.Sscanf(v, "%d%s", &n, &unit); err != nil {
		return 0, fmt.Errorf("bad memory limit %q", v)
	}
	switch unit {
	case "MiB", "MB", "M":
		n <<= 20
	case "GiB", "GB", "G":
		n <<= 30
	default:
		return 0, fmt.Errorf("bad memory unit in %q", v)
	}
	if n < 64<<20 || n > 8<<30 {
		return 0, fmt.Errorf("memory limit %q out of range", v)
	}
	return n, nil
}

// ScenarioState returns the learner-safe state of a scenario session.
func (s *Service) ScenarioState(ctx context.Context, user ports.User, id string) (ScenarioView, error) {
	l, err := s.ownedSession(ctx, user.ID, id, session.ModeScenario)
	if err != nil {
		return ScenarioView{}, err
	}
	run, err := s.store.ScenarioRun(ctx, l.ID)
	if err != nil {
		return ScenarioView{}, err
	}
	return s.scenarioView(l, run)
}

func (s *Service) scenarioView(l session.Session, run ports.ScenarioRun) (ScenarioView, error) {
	catalog := s.catalog.Get()
	sc, ok := catalog.Scenarios[run.ContentID]
	if !ok {
		return ScenarioView{}, ErrNotFound
	}
	v := ScenarioView{SessionID: l.ID, Status: string(l.Status), Mode: ScenarioModeNormal, ID: sc.ID, Title: sc.Title, Category: string(sc.Category),
		Difficulty: sc.Difficulty, Description: sc.Description, Objectives: sc.Objectives, RelatedDocs: sc.RelatedDocs, Verified: run.VerifiedAt != nil}
	if run.Mode == ScenarioModeGuide {
		var err error
		v.Guide, err = scenarioGuideView(run, catalog.Dictionary)
		if err != nil {
			return ScenarioView{}, err
		}
		v.Mode = ScenarioModeGuide
	} else {
		v.MaxHintLevel = run.MaxHintLevel
	}
	v.Hints = sc.HintsUpTo(v.MaxHintLevel)
	if run.VerifiedAt != nil && run.QuizAnsweredAt == nil {
		v.Quiz = &QuizView{Question: sc.ReviewQuiz.Question, Choices: sc.ReviewQuiz.Choices}
	}
	return v, nil
}

// ScenarioHint reveals hints up to level (1..3); revealing is recorded.
func (s *Service) ScenarioHint(ctx context.Context, user ports.User, id string, level int) (ScenarioView, error) {
	if level < 1 || level > 3 {
		return ScenarioView{}, fmt.Errorf("%w: hint level must be 1..3", ErrBadRequest)
	}
	defer s.locks.lock(id)()
	l, err := s.ownedSession(ctx, user.ID, id, session.ModeScenario)
	if err != nil {
		return ScenarioView{}, err
	}
	if err := requireRunning(l); err != nil {
		return ScenarioView{}, err
	}
	run, err := s.store.ScenarioRun(ctx, l.ID)
	if err != nil {
		return ScenarioView{}, err
	}
	if run.Mode == ScenarioModeGuide {
		return ScenarioView{}, fmt.Errorf("%w: hints are unavailable in guide mode", ErrInvalidState)
	}
	if level > run.MaxHintLevel+1 {
		return ScenarioView{}, fmt.Errorf("%w: open level %d first", ErrBadRequest, run.MaxHintLevel+1)
	}
	if level > run.MaxHintLevel {
		run.MaxHintLevel = level
		if err := s.store.UpdateScenarioRun(ctx, run); err != nil {
			return ScenarioView{}, err
		}
	}
	s.touch(ctx, l.ID)
	return s.ScenarioState(ctx, user, id)
}

// VerifyScenario runs verify.sh.
func (s *Service) VerifyScenario(ctx context.Context, user ports.User, id, ip string) (VerifyResult, ScenarioView, error) {
	defer s.locks.lock(id)()
	l, err := s.ownedSession(ctx, user.ID, id, session.ModeScenario)
	if err != nil {
		return VerifyResult{}, ScenarioView{}, err
	}
	if err := requireRunning(l); err != nil {
		return VerifyResult{}, ScenarioView{}, err
	}
	run, err := s.store.ScenarioRun(ctx, l.ID)
	if err != nil {
		return VerifyResult{}, ScenarioView{}, err
	}
	sc, ok := s.catalog.Get().Scenarios[run.ContentID]
	if !ok {
		return VerifyResult{}, ScenarioView{}, ErrNotFound
	}
	rt, err := s.runtimeFor(l.RuntimeType)
	if err != nil {
		return VerifyResult{}, ScenarioView{}, err
	}
	vctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), scenarioVerifyTimeout+10*time.Second)
	defer cancel()
	res, err := labops.RunScript(vctx, rt, refOf(l), sc.VerifyScript, scenarioVerifyTimeout)
	if err != nil {
		return VerifyResult{}, ScenarioView{}, fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	now := s.clock.Now()
	passed := res.Passed()
	err = s.store.WithTx(ctx, func(tx ports.Store) error {
		if err := tx.InsertAttempt(ctx, ports.Attempt{UserID: user.ID, SessionID: l.ID, ContentID: sc.ID, Mode: "scenario", Passed: passed,
			ElapsedSec: int(now.Sub(run.StartedAt).Seconds()), HintLevelUsed: run.MaxHintLevel, VerifyOutput: res.Output, CreatedAt: now}); err != nil {
			return err
		}
		comps, err := tx.ScenarioCompletions(ctx, user.ID)
		if err != nil {
			return err
		}
		c := comps[sc.ID]
		c.UserID, c.ContentID = user.ID, sc.ID
		if c.Status == "" {
			c.Status = "in_progress"
		}
		if passed && run.VerifiedAt == nil {
			run.VerifiedAt = &now
			if c.Status != "completed" {
				c.Status = "verified"
			}
			if err := tx.UpdateScenarioRun(ctx, run); err != nil {
				return err
			}
		}
		return tx.UpsertScenarioCompletion(ctx, c)
	})
	if err != nil {
		return VerifyResult{}, ScenarioView{}, err
	}
	s.metrics.Inc("linuxgym_verify_total", "mode", "scenario", "passed", fmt.Sprint(passed))
	s.audit(ctx, &user.ID, "scenario.verify", sc.ID, map[bool]string{true: "success", false: "failure"}[passed], ip, map[string]any{"session": l.ID})
	s.touch(ctx, l.ID)
	view, err := s.ScenarioState(ctx, user, id)
	return VerifyResult{Passed: passed, Output: res.Output, Truncated: res.Truncated, TimedOut: res.TimedOut}, view, err
}

// AnswerQuiz records the root-cause quiz answer and ends the scenario.
func (s *Service) AnswerQuiz(ctx context.Context, user ports.User, id string, choice int, ip string) (QuizResult, error) {
	defer s.locks.lock(id)()
	l, err := s.ownedSession(ctx, user.ID, id, session.ModeScenario)
	if err != nil {
		return QuizResult{}, err
	}
	run, err := s.store.ScenarioRun(ctx, l.ID)
	if err != nil {
		return QuizResult{}, err
	}
	if run.VerifiedAt == nil || run.QuizAnsweredAt != nil {
		return QuizResult{}, fmt.Errorf("%w: quiz is not open", ErrInvalidState)
	}
	sc, ok := s.catalog.Get().Scenarios[run.ContentID]
	if !ok {
		return QuizResult{}, ErrNotFound
	}
	q := sc.ReviewQuiz
	if choice < 0 || choice >= len(q.Choices) {
		return QuizResult{}, fmt.Errorf("%w: choice out of range", ErrBadRequest)
	}
	now := s.clock.Now()
	correct := choice == q.CorrectIndex
	clearSec := int(run.VerifiedAt.Sub(run.StartedAt).Seconds())
	err = s.store.WithTx(ctx, func(tx ports.Store) error {
		run.QuizAnsweredAt, run.QuizPassed = &now, correct
		if err := tx.UpdateScenarioRun(ctx, run); err != nil {
			return err
		}
		comps, err := tx.ScenarioCompletions(ctx, user.ID)
		if err != nil {
			return err
		}
		c := comps[sc.ID]
		c.UserID, c.ContentID = user.ID, sc.ID
		c.ClearCount++
		if c.FirstClearedAt == nil {
			c.FirstClearedAt = &now
		}
		c.LastClearedAt = &now
		if c.BestClearSec == 0 || clearSec < c.BestClearSec {
			c.BestClearSec = clearSec
		}
		if run.MaxHintLevel > c.MaxHintLevelUsed {
			c.MaxHintLevelUsed = run.MaxHintLevel
		}
		if correct {
			c.Status, c.QuizPassed = "completed", true
		} else if c.Status != "completed" {
			c.Status = "verified"
		}
		if err := tx.UpsertScenarioCompletion(ctx, c); err != nil {
			return err
		}
		return tx.AddDailyStat(ctx, user.ID, s.today(), 0, 1, clearSec)
	})
	if err != nil {
		return QuizResult{}, err
	}
	s.audit(ctx, &user.ID, "scenario.quiz", sc.ID, map[bool]string{true: "success", false: "failure"}[correct], ip, map[string]any{"session": l.ID})
	if err := s.terminate(ctx, l, session.EndCompleted); err != nil {
		s.log.Error("terminate after quiz failed; reaper will retry", "session", l.ID, "err", err)
	}
	return QuizResult{Correct: correct, CorrectIndex: q.CorrectIndex, Explanation: q.Explanation}, nil
}

// ResetScenario restores the post-setup snapshot, or fully re-provisions
// when block devices are involved (snapshots do not cover passthrough disks).
func (s *Service) ResetScenario(ctx context.Context, user ports.User, id, ip string) (ScenarioView, error) {
	defer s.locks.lock(id)()
	l, err := s.ownedSession(ctx, user.ID, id, session.ModeScenario)
	if err != nil {
		return ScenarioView{}, err
	}
	if err := requireRunning(l); err != nil {
		return ScenarioView{}, err
	}
	run, err := s.store.ScenarioRun(ctx, l.ID)
	if err != nil {
		return ScenarioView{}, err
	}
	sc, ok := s.catalog.Get().Scenarios[run.ContentID]
	if !ok {
		return ScenarioView{}, ErrNotFound
	}
	rt, err := s.runtimeFor(l.RuntimeType)
	if err != nil {
		return ScenarioView{}, err
	}
	if err := l.Transition(session.StatusResetting); err != nil {
		return ScenarioView{}, err
	}
	if err := s.store.UpdateLabSession(ctx, l); err != nil {
		return ScenarioView{}, err
	}
	s.shells.closeAll(l.ID)
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), createTimeout+scenarioSetupTimeout)
	defer cancel()
	if len(l.AllocatedLoops) == 0 {
		err = rt.Restore(rctx, refOf(l), SnapshotName)
	} else {
		_, _ = rt.Exec(rctx, refOf(l), sandbox.ExecRequest{Cmd: []string{"/bin/sh", "-c", "umount -a -t ext4,xfs,btrfs 2>/dev/null; mdadm --stop --scan 2>/dev/null; true"}, Timeout: 20 * time.Second})
		if err = rt.Destroy(rctx, refOf(l)); err == nil {
			if _, err = s.store.ReleaseLoops(rctx, l.ID); err == nil {
				l.AllocatedLoops = nil
				err = s.provisionScenario(rctx, &l, sc)
			}
		}
	}
	if err != nil {
		s.failSession(l, err)
		return ScenarioView{}, fmt.Errorf("%w: reset: %v", ErrSandboxFailed, err)
	}
	if err := l.Transition(session.StatusRunning); err != nil {
		return ScenarioView{}, err
	}
	storeCtx, cancelStore := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelStore()
	if run.Mode == ScenarioModeGuide {
		run.GuideStep = 0
		run.GuideGeneration++
		run.VerifiedAt, run.QuizAnsweredAt, run.QuizPassed = nil, nil, false
		err = s.store.WithTx(storeCtx, func(tx ports.Store) error {
			if err := tx.UpdateScenarioRun(storeCtx, run); err != nil {
				return err
			}
			return tx.UpdateLabSession(storeCtx, l)
		})
	} else {
		err = s.store.UpdateLabSession(storeCtx, l)
	}
	if err != nil {
		s.failSession(l, err)
		return ScenarioView{}, err
	}
	s.audit(storeCtx, &user.ID, "scenario.reset", sc.ID, "success", ip, map[string]any{"session": l.ID})
	s.touch(storeCtx, l.ID)
	return s.scenarioView(l, run)
}
