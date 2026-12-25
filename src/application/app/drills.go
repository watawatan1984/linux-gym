package app

import (
	"context"
	"fmt"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/labops"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/session"
	"github.com/watawatan1984/linux-gym/src/domain/srs"
)

// DrillView is what the learner sees for the current drill set.
type DrillView struct {
	SessionID   string         `json:"session_id"`
	Status      string         `json:"status"`
	Level       content.Level  `json:"level"`
	Position    int            `json:"position"`
	Total       int            `json:"total"`
	Completed   bool           `json:"completed"`
	Item        *DrillItemView `json:"item,omitempty"`
	Results     []string       `json:"results"`
	TodaySolved int            `json:"today_solved"`
	DailyGoal   int            `json:"daily_goal"`
}

// DrillItemView is the learner-safe view of a drill (no scripts).
type DrillItemView struct {
	ID               string     `json:"id"`
	Category         string     `json:"category"`
	Title            string     `json:"title"`
	Difficulty       int        `json:"difficulty"`
	Core             bool       `json:"core"`
	EstimatedSeconds int        `json:"estimated_seconds"`
	Prompt           string     `json:"prompt"`
	RelatedDocs      []string   `json:"related_docs"`
	Hints            []string   `json:"hints"`
	HintsAvailable   int        `json:"hints_available"`
	AnswerAvailable  bool       `json:"answer_available"`
	Attempts         int        `json:"attempts"`
	StartedAt        *time.Time `json:"started_at,omitempty"`
}

// DrillAnswerView contains the answer requested for the current drill.
type DrillAnswerView struct {
	ContentID string `json:"content_id"`
	Answer    string `json:"answer"`
}

// VerifyResult is the grading outcome.
type VerifyResult struct {
	Passed    bool      `json:"passed"`
	Output    string    `json:"output"`
	Truncated bool      `json:"truncated"`
	TimedOut  bool      `json:"timed_out"`
	State     DrillView `json:"state"`
}

func currentIndex(items []ports.DrillItem) int {
	for i, it := range items {
		if it.Result == "" {
			return i
		}
	}
	return len(items)
}

// An answer without a hint uses a reserved HintsShown value to persist SRS
// assistance without consuming the first visible hint. As soon as a real hint
// is shown, the ordinary count carries the same assistance information.
const drillAnswerOnly = content.MaxHints + 1

func visibleDrillHints(stored int) int {
	if stored == drillAnswerOnly {
		return 0
	}
	return stored
}

func (s *Service) drillView(ctx context.Context, l session.Session, items []ports.DrillItem, user ports.User) (DrillView, error) {
	cat := s.catalog.Get()
	v := DrillView{SessionID: l.ID, Status: string(l.Status), Total: len(items), DailyGoal: user.DailyGoalCount}
	idx := currentIndex(items)
	v.Position = idx
	v.Completed = idx >= len(items)
	for _, it := range items {
		v.Results = append(v.Results, it.Result)
		// Every item of a set belongs to one class.
		if d, ok := cat.Drills[it.ContentID]; ok && v.Level == "" {
			v.Level = d.Level()
		}
	}
	if !v.Completed {
		it := items[idx]
		d, ok := cat.Drills[it.ContentID]
		if !ok {
			return v, fmt.Errorf("%w: drill %s no longer exists", ErrNotFound, it.ContentID)
		}
		hints := d.Hints[:min(visibleDrillHints(it.HintsShown), len(d.Hints))]
		v.Item = &DrillItemView{ID: d.ID, Category: string(d.Category), Title: d.Title, Difficulty: d.Difficulty, Core: d.Core,
			EstimatedSeconds: d.EstimatedSeconds, Prompt: d.Prompt, RelatedDocs: d.RelatedDocs,
			Hints: append([]string{}, hints...), HintsAvailable: len(d.Hints), AnswerAvailable: d.HasAnswer(),
			Attempts: it.Attempts, StartedAt: it.StartedAt}
	}
	stats, err := s.store.DailyStats(ctx, user.ID, s.today(), s.today())
	if err != nil {
		return v, err
	}
	if len(stats) > 0 {
		v.TodaySolved = stats[0].DrillsSolvedCount
	}
	return v, nil
}

// categoryOrder is the display position of each drill category.
var categoryOrder = func() map[content.DrillCategory]int {
	out := map[content.DrillCategory]int{}
	for i, c := range content.DrillCategories {
		out[c] = i
	}
	return out
}()

// drillLevel resolves the class of a request: the one asked for, else the
// learner's saved one, else beginner.
func drillLevel(user ports.User, asked string) (content.Level, error) {
	if asked == "" {
		asked = user.DrillLevel
	}
	if asked == "" {
		return content.LevelBeginner, nil
	}
	if l := content.Level(asked); l.Valid() {
		return l, nil
	}
	return "", fmt.Errorf("%w: unknown class", ErrBadRequest)
}

// StartDrillSet composes the next set (SRS) from one class and provisions a
// container. An empty level means the learner's saved class; a given one is
// saved for next time.
func (s *Service) StartDrillSet(ctx context.Context, user ports.User, asked, ip string) (DrillView, error) {
	level, err := drillLevel(user, asked)
	if err != nil {
		return DrillView{}, err
	}
	defer s.locks.lock(userKey(user.ID))()
	cat := s.catalog.Get()
	progress, err := s.store.Progress(ctx, user.ID)
	if err != nil {
		return DrillView{}, err
	}
	var cands []srs.Candidate
	for _, d := range cat.Drills {
		if d.Status == content.StatusReady && d.Level() == level {
			cands = append(cands, srs.Candidate{ID: d.ID, Difficulty: d.Difficulty, Core: d.Core, Category: categoryOrder[d.Category]})
		}
	}
	ids := srs.ComposeSet(cands, progress, s.clock.Now(), s.limits.DrillSetSize)
	if len(ids) == 0 {
		return DrillView{}, fmt.Errorf("%w: no drills available", ErrNotFound)
	}
	l, err := s.beginSession(ctx, user.ID, session.ModeDrill, "docker", ids[0], func(tx ports.Store, l session.Session) error {
		if string(level) != user.DrillLevel {
			if err := tx.SetDrillLevel(ctx, user.ID, string(level), s.clock.Now()); err != nil {
				return err
			}
		}
		items := make([]ports.DrillItem, len(ids))
		for i, id := range ids {
			items[i] = ports.DrillItem{SessionID: l.ID, Position: i, ContentID: id}
		}
		return tx.InsertDrillItems(ctx, items)
	})
	if err != nil {
		return DrillView{}, err
	}
	unlock := s.locks.lock(l.ID)
	defer unlock()
	release, err := s.acquireProvisionSlot(ctx)
	if err != nil {
		s.failSession(l, err)
		return DrillView{}, err
	}
	defer release()
	if err := s.createDrillInstance(ctx, l); err != nil {
		s.failSession(l, err)
		return DrillView{}, fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	items, err := s.store.DrillItems(ctx, l.ID)
	if err != nil {
		s.failSession(l, err)
		return DrillView{}, err
	}
	if err := s.prepareDrillItem(ctx, l, &items[0]); err != nil {
		s.failSession(l, err)
		return DrillView{}, err
	}
	if err := l.Transition(session.StatusRunning); err != nil {
		return DrillView{}, err
	}
	if err := s.store.UpdateLabSession(ctx, l); err != nil {
		return DrillView{}, err
	}
	s.audit(ctx, &user.ID, "session.start", l.ID, "success", ip, map[string]any{"mode": "drill", "level": level, "items": ids})
	s.metrics.Inc("linuxgym_sessions_started_total", "mode", "drill")
	s.metrics.Inc("linuxgym_drill_sets_started_total", "level", string(level))
	return s.drillView(ctx, l, items, user)
}

func (s *Service) prepareDrillItem(ctx context.Context, l session.Session, it *ports.DrillItem) error {
	d, err := s.catalog.Get().Drill(it.ContentID)
	if err != nil {
		return fmt.Errorf("%w: drill %s", ErrNotFound, it.ContentID)
	}
	s.shells.closeAll(l.ID) // learner shells are killed by the cleanup anyway
	pctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), labops.CleanupTimeout+labops.SetupTimeout+10*time.Second)
	defer cancel()
	start := s.clock.Now()
	err = labops.Prepare(pctx, s.drillRT, refOf(l), d.SetupScript)
	s.metrics.Observe("linuxgym_drill_prepare_seconds", s.clock.Now().Sub(start).Seconds())
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	if it.StartedAt == nil {
		now := s.clock.Now()
		it.StartedAt = &now
	}
	return s.store.UpdateDrillItem(ctx, *it)
}

// DrillState returns the current state of a drill session.
func (s *Service) DrillState(ctx context.Context, user ports.User, id string) (DrillView, error) {
	l, err := s.ownedSession(ctx, user.ID, id, session.ModeDrill)
	if err != nil {
		return DrillView{}, err
	}
	items, err := s.store.DrillItems(ctx, l.ID)
	if err != nil {
		return DrillView{}, err
	}
	return s.drillView(ctx, l, items, user)
}

// DrillHint reveals the next hint of the current item.
func (s *Service) DrillHint(ctx context.Context, user ports.User, id string) (DrillView, error) {
	defer s.locks.lock(id)()
	l, items, idx, d, err := s.currentDrill(ctx, user, id)
	if err != nil {
		return DrillView{}, err
	}
	it := &items[idx]
	if shown := visibleDrillHints(it.HintsShown); shown < len(d.Hints) {
		it.HintsShown = shown + 1
		if err := s.store.UpdateDrillItem(ctx, *it); err != nil {
			return DrillView{}, err
		}
	}
	s.touch(ctx, l.ID)
	return s.drillView(ctx, l, items, user)
}

// RevealDrillAnswer records help use for the requested current item.
func (s *Service) RevealDrillAnswer(ctx context.Context, user ports.User, id, contentID string) (DrillAnswerView, error) {
	defer s.locks.lock(id)()
	l, items, idx, d, err := s.currentDrill(ctx, user, id)
	if err != nil {
		return DrillAnswerView{}, err
	}
	if d.ID != contentID || l.CurrentContentID != contentID {
		return DrillAnswerView{}, fmt.Errorf("%w: drill is no longer the current item", ErrInvalidState)
	}
	if !d.HasAnswer() {
		return DrillAnswerView{}, fmt.Errorf("%w: answer is unavailable", ErrNotFound)
	}
	it := &items[idx]
	if it.HintsShown == 0 {
		it.HintsShown = drillAnswerOnly
		if err := s.store.UpdateDrillItem(ctx, *it); err != nil {
			return DrillAnswerView{}, err
		}
	}
	s.touch(ctx, l.ID)
	return DrillAnswerView{ContentID: d.ID, Answer: d.Answer}, nil
}

func (s *Service) currentDrill(ctx context.Context, user ports.User, id string) (session.Session, []ports.DrillItem, int, *content.Drill, error) {
	l, err := s.ownedSession(ctx, user.ID, id, session.ModeDrill)
	if err != nil {
		return l, nil, 0, nil, err
	}
	if err := requireRunning(l); err != nil {
		return l, nil, 0, nil, err
	}
	items, err := s.store.DrillItems(ctx, l.ID)
	if err != nil {
		return l, nil, 0, nil, err
	}
	idx := currentIndex(items)
	if idx >= len(items) {
		return l, nil, 0, nil, fmt.Errorf("%w: set already completed", ErrInvalidState)
	}
	d, err := s.catalog.Get().Drill(items[idx].ContentID)
	if err != nil {
		return l, nil, 0, nil, fmt.Errorf("%w: drill %s", ErrNotFound, items[idx].ContentID)
	}
	return l, items, idx, d, nil
}

// VerifyDrill grades the current item; on success the SRS state is updated
// and the next item is prepared.
func (s *Service) VerifyDrill(ctx context.Context, user ports.User, id, ip string) (VerifyResult, error) {
	defer s.locks.lock(id)()
	l, items, idx, d, err := s.currentDrill(ctx, user, id)
	if err != nil {
		return VerifyResult{}, err
	}
	vctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), labops.VerifyTimeout+10*time.Second)
	defer cancel()
	res, err := labops.RunScript(vctx, s.drillRT, refOf(l), d.VerifyScript, labops.VerifyTimeout)
	if err != nil {
		return VerifyResult{}, fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	now := s.clock.Now()
	it := &items[idx]
	it.Attempts++
	elapsed := 0
	if it.StartedAt != nil {
		elapsed = int(now.Sub(*it.StartedAt).Seconds())
	}
	passed := res.Passed()
	hintLevel := it.HintsShown
	if hintLevel == drillAnswerOnly {
		hintLevel = 1
	}
	err = s.store.WithTx(ctx, func(tx ports.Store) error {
		if err := tx.InsertAttempt(ctx, ports.Attempt{UserID: user.ID, SessionID: l.ID, ContentID: d.ID, Mode: "drill", Passed: passed,
			ElapsedSec: elapsed, HintLevelUsed: hintLevel, VerifyOutput: res.Output, CreatedAt: now}); err != nil {
			return err
		}
		if passed {
			it.Result, it.FinishedAt = "passed", &now
			if err := s.applySRS(ctx, tx, user.ID, d, srs.Outcome{Passed: true, FirstTry: it.Attempts == 1, HintUsed: hintLevel > 0,
				ElapsedSec: elapsed, EstimatedSec: d.EstimatedSeconds}); err != nil {
				return err
			}
			if err := tx.AddDailyStat(ctx, user.ID, s.today(), 1, 0, elapsed); err != nil {
				return err
			}
		}
		return tx.UpdateDrillItem(ctx, *it)
	})
	if err != nil {
		return VerifyResult{}, err
	}
	s.metrics.Inc("linuxgym_verify_total", "mode", "drill", "passed", fmt.Sprint(passed))
	s.audit(ctx, &user.ID, "drill.verify", d.ID, map[bool]string{true: "success", false: "failure"}[passed], ip, map[string]any{"session": l.ID, "attempt": it.Attempts})
	if passed {
		if err := s.advance(ctx, &l, items, idx); err != nil {
			return VerifyResult{}, err
		}
		if l2, err := s.store.LabSession(ctx, l.ID); err == nil {
			l = l2
		}
	}
	s.touch(ctx, l.ID)
	view, err := s.drillView(ctx, l, items, user)
	return VerifyResult{Passed: passed, Output: res.Output, Truncated: res.Truncated, TimedOut: res.TimedOut, State: view}, err
}

func (s *Service) applySRS(ctx context.Context, tx ports.Store, uid int64, d *content.Drill, o srs.Outcome) error {
	all, err := tx.Progress(ctx, uid)
	if err != nil {
		return err
	}
	p, ok := all[d.ID]
	if !ok {
		p = srs.Progress{ContentID: d.ID, Box: srs.MinBox}
	}
	return tx.UpsertProgress(ctx, uid, srs.Apply(p, o, s.clock.Now()))
}

func (s *Service) advance(ctx context.Context, l *session.Session, items []ports.DrillItem, idx int) error {
	next := idx + 1
	if next >= len(items) {
		// Set finished: free the sandbox right away.
		return s.terminate(ctx, *l, session.EndCompleted)
	}
	l.CurrentContentID = items[next].ContentID
	if err := s.store.UpdateLabSession(ctx, *l); err != nil {
		return err
	}
	if err := s.prepareDrillItem(ctx, *l, &items[next]); err != nil {
		s.failSession(*l, err)
		return err
	}
	return nil
}

// SkipDrill gives up on the current item (counts as a failure for SRS).
func (s *Service) SkipDrill(ctx context.Context, user ports.User, id, ip string) (DrillView, error) {
	defer s.locks.lock(id)()
	l, items, idx, d, err := s.currentDrill(ctx, user, id)
	if err != nil {
		return DrillView{}, err
	}
	now := s.clock.Now()
	it := &items[idx]
	it.Result, it.FinishedAt = "skipped", &now
	if err := s.store.WithTx(ctx, func(tx ports.Store) error {
		if err := s.applySRS(ctx, tx, user.ID, d, srs.Outcome{Skipped: true}); err != nil {
			return err
		}
		return tx.UpdateDrillItem(ctx, *it)
	}); err != nil {
		return DrillView{}, err
	}
	s.audit(ctx, &user.ID, "drill.skip", d.ID, "success", ip, map[string]any{"session": l.ID})
	if err := s.advance(ctx, &l, items, idx); err != nil {
		return DrillView{}, err
	}
	if l2, err := s.store.LabSession(ctx, l.ID); err == nil {
		l = l2
	}
	return s.drillView(ctx, l, items, user)
}

// ResetDrill re-runs the setup of the current item.
func (s *Service) ResetDrill(ctx context.Context, user ports.User, id, ip string) (DrillView, error) {
	defer s.locks.lock(id)()
	l, items, idx, d, err := s.currentDrill(ctx, user, id)
	if err != nil {
		return DrillView{}, err
	}
	if err := l.Transition(session.StatusResetting); err != nil {
		return DrillView{}, err
	}
	if err := s.store.UpdateLabSession(ctx, l); err != nil {
		return DrillView{}, err
	}
	if err := s.prepareDrillItem(ctx, l, &items[idx]); err != nil {
		s.failSession(l, err)
		return DrillView{}, err
	}
	if err := l.Transition(session.StatusRunning); err != nil {
		return DrillView{}, err
	}
	if err := s.store.UpdateLabSession(ctx, l); err != nil {
		return DrillView{}, err
	}
	s.audit(ctx, &user.ID, "drill.reset", d.ID, "success", ip, map[string]any{"session": l.ID})
	s.touch(ctx, l.ID)
	return s.drillView(ctx, l, items, user)
}
