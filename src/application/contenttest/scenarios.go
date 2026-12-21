package contenttest

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/labops"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

// ScenarioService is the subset of the application service the scenario
// gate drives. It is satisfied by *app.Service, so the gate exercises the
// same provisioning, loop allocation, snapshot/reset and grading code that
// learners use — not a test-only shortcut.
type ScenarioService interface {
	StartScenario(ctx context.Context, user ports.User, contentID, ip string) (app.ScenarioView, error)
	VerifyScenario(ctx context.Context, user ports.User, id, ip string) (app.VerifyResult, app.ScenarioView, error)
	ResetScenario(ctx context.Context, user ports.User, id, ip string) (app.ScenarioView, error)
	AnswerQuiz(ctx context.Context, user ports.User, id string, choice int, ip string) (app.QuizResult, error)
	EndSession(ctx context.Context, userID int64, id string) error
}

// ScenarioStep is one recorded step of a scenario gate run.
type ScenarioStep struct {
	Name     string
	Duration time.Duration
	Detail   string
}

// ScenarioResult is the outcome for one scenario.
type ScenarioResult struct {
	ID       string
	OK       bool
	Problem  string
	Steps    []ScenarioStep
	Duration time.Duration
}

const solutionTimeout = 5 * time.Minute

// RunScenario proves that one scenario is gradable end to end:
//
//	start (provision + setup + snapshot)  -> verify must FAIL with a reason
//	wrong.sh (plausible half-fix)          -> verify must FAIL (no false pass)
//	reset                                  -> verify must FAIL with the same
//	                                          message as before (same outage)
//	solution.sh                            -> verify must PASS
//	review quiz with correct_index         -> must be judged correct; the
//	                                          session ends and the instance
//	                                          is destroyed.
func RunScenario(ctx context.Context, svc ScenarioService, rt sandbox.Runtime, user ports.User, sc *content.Scenario) (res ScenarioResult) {
	start := time.Now()
	res.ID = sc.ID
	step := func(name string, fn func() (string, error)) error {
		t := time.Now()
		detail, err := fn()
		res.Steps = append(res.Steps, ScenarioStep{Name: name, Duration: time.Since(t), Detail: detail})
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	fail := func(err error) ScenarioResult {
		res.Problem = err.Error()
		res.Duration = time.Since(start)
		return res
	}
	if sc.SolutionScript == "" {
		return fail(errors.New("no solution.sh"))
	}
	if sc.WrongScript == "" {
		return fail(errors.New("no wrong.sh"))
	}
	var sid, before string
	ended := false
	defer func() {
		if sid != "" && !ended {
			cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
			defer cancel()
			_ = svc.EndSession(cctx, user.ID, sid)
		}
	}()
	ref := func() sandbox.Ref { return sandbox.Ref{Name: session.InstanceNameFor(sid), SessionID: sid} }
	expect := func(want bool, why string) func() (string, error) {
		return func() (string, error) {
			r, _, err := svc.VerifyScenario(ctx, user, sid, "gate")
			if err != nil {
				return "", err
			}
			out := strings.TrimSpace(r.Output)
			switch {
			case r.TimedOut:
				return out, errors.New("verify.sh timed out")
			case r.Passed != want && want:
				return out, fmt.Errorf("verify rejects the correct state: %q", out)
			case r.Passed != want:
				return out, fmt.Errorf("verify passes %s (false pass): %q", why, out)
			case !want && out == "":
				return out, fmt.Errorf("verify fails %s silently; it must tell the learner what is still wrong", why)
			}
			return out, nil
		}
	}
	run := func(name, script string) func() (string, error) {
		return func() (string, error) {
			return "", labops.MustRun(ctx, rt, ref(), name, script, solutionTimeout)
		}
	}
	if err := step("start", func() (string, error) {
		v, err := svc.StartScenario(ctx, user, sc.ID, "gate")
		sid = v.SessionID
		return v.Status, err
	}); err != nil {
		return fail(err)
	}
	for _, s := range []struct {
		name string
		fn   func() (string, error)
	}{
		{"verify-before", func() (string, error) {
			out, err := expect(false, "before the learner did anything")()
			before = out
			return out, err
		}},
		{"wrong", run("wrong.sh", sc.WrongScript)},
		{"verify-wrong", expect(false, "after the wrong fix (wrong.sh)")},
		{"reset", func() (string, error) {
			v, err := svc.ResetScenario(ctx, user, sid, "gate")
			return v.Status, err
		}},
		{"verify-after-reset", func() (string, error) {
			out, err := expect(false, "right after a reset")()
			if err == nil && out != before {
				// A reset must bring back exactly the original outage, not
				// a half-booted or different state.
				return out, fmt.Errorf("after a reset verify reports %q, but before the learner started it reported %q", out, before)
			}
			return out, err
		}},
		{"solution", run("solution.sh", sc.SolutionScript)},
		{"verify-solution", expect(true, "")},
		{"quiz", func() (string, error) {
			q, err := svc.AnswerQuiz(ctx, user, sid, sc.ReviewQuiz.CorrectIndex, "gate")
			if err != nil {
				return "", err
			}
			ended = true
			if !q.Correct {
				return "", errors.New("the correct_index answer was judged wrong")
			}
			return "", nil
		}},
		{"destroyed", func() (string, error) {
			refs, err := rt.List(ctx)
			if err != nil {
				return "", err
			}
			for _, r := range refs {
				if r.SessionID == sid {
					return "", fmt.Errorf("instance %s still exists after the scenario ended", r.Name)
				}
			}
			return "", nil
		}},
	} {
		if err := step(s.name, s.fn); err != nil {
			return fail(err)
		}
	}
	res.OK = true
	res.Duration = time.Since(start)
	return res
}

// RunScenarios runs the gate for every scenario whose id contains filter.
// Draft scenarios are included only when includeDrafts is set. Scenarios run
// one at a time: NAS scenarios share the host loop-device pool and md
// device namespace.
func RunScenarios(ctx context.Context, svc ScenarioService, rt sandbox.Runtime, user ports.User, cat *content.Catalog, filter string, includeDrafts bool) []ScenarioResult {
	var ids []string
	for id, sc := range cat.Scenarios {
		if !strings.Contains(id, filter) || (sc.Status != content.StatusReady && !includeDrafts) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]ScenarioResult, 0, len(ids))
	for _, id := range ids {
		out = append(out, RunScenario(ctx, svc, rt, user, cat.Scenarios[id]))
	}
	return out
}
