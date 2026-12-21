// Package contenttest proves every ready drill is gradable: from the
// prepared state verify must FAIL (no false pass), and after the reference
// solution verify must PASS (no false fail). It runs all drills through one
// instance, exactly like a learner's drill set, so workspace isolation
// between items is exercised too.
package contenttest

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/labops"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

// Report is the result for one drill.
type Report struct {
	ID       string
	OK       bool
	Problem  string
	Duration time.Duration
}

// RunDrills runs the check for every drill whose id matches filter ("" = all)
// on one instance.
func RunDrills(ctx context.Context, rt sandbox.Runtime, ref sandbox.Ref, cat *content.Catalog, filter string) []Report {
	return RunDrillsOn(ctx, rt, []sandbox.Ref{ref}, cat, filter)
}

// RunDrillsOn spreads the drills over several instances (one worker per
// instance, drills on one instance run sequentially like a learner's set)
// and returns the reports sorted by id.
func RunDrillsOn(ctx context.Context, rt sandbox.Runtime, refs []sandbox.Ref, cat *content.Catalog, filter string) []Report {
	ids := make([]string, 0, len(cat.Drills))
	for id := range cat.Drills {
		if filter == "" || strings.Contains(id, filter) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	out := make([]Report, len(ids))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for _, ref := range refs {
		wg.Add(1)
		go func(ref sandbox.Ref) {
			defer wg.Done()
			for i := range jobs {
				start := time.Now()
				r := Report{ID: ids[i]}
				if err := checkDrill(ctx, rt, ref, cat.Drills[ids[i]]); err != nil {
					r.Problem = err.Error()
				} else {
					r.OK = true
				}
				r.Duration = time.Since(start)
				out[i] = r
			}
		}(ref)
	}
	for i := range ids {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}

func checkDrill(ctx context.Context, rt sandbox.Runtime, ref sandbox.Ref, d *content.Drill) error {
	if err := labops.Prepare(ctx, rt, ref, d.SetupScript); err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	before, err := labops.RunScript(ctx, rt, ref, d.VerifyScript, labops.VerifyTimeout)
	if err != nil {
		return fmt.Errorf("verify (unsolved): %w", err)
	}
	if before.Passed() {
		return fmt.Errorf("verify passes without solving the drill (false pass): %q", before.Output)
	}
	if strings.TrimSpace(before.Output) == "" {
		return fmt.Errorf("verify fails silently; it must explain what is wrong")
	}
	// A plausible wrong answer must be rejected too (lenient graders).
	if d.WrongScript == "" {
		return fmt.Errorf("no wrong_script")
	}
	if err := labops.MustRun(ctx, rt, ref, "wrong answer", d.WrongScript, labops.SetupTimeout); err != nil {
		return err
	}
	wrong, err := labops.RunScript(ctx, rt, ref, d.VerifyScript, labops.VerifyTimeout)
	if err != nil {
		return fmt.Errorf("verify (wrong answer): %w", err)
	}
	if wrong.Passed() {
		return fmt.Errorf("verify accepts the wrong answer (false pass): %q", wrong.Output)
	}
	if strings.TrimSpace(wrong.Output) == "" {
		return fmt.Errorf("verify rejects the wrong answer silently; it must explain what is wrong")
	}
	if err := labops.Prepare(ctx, rt, ref, d.SetupScript); err != nil {
		return fmt.Errorf("prepare after wrong answer: %w", err)
	}
	if d.SolutionScript == "" {
		return fmt.Errorf("no solution_script")
	}
	if err := labops.MustRun(ctx, rt, ref, "solution", d.SolutionScript, labops.SetupTimeout); err != nil {
		return err
	}
	after, err := labops.RunScript(ctx, rt, ref, d.VerifyScript, labops.VerifyTimeout)
	if err != nil {
		return fmt.Errorf("verify (solved): %w", err)
	}
	if !after.Passed() {
		return fmt.Errorf("verify fails after the reference solution (false fail), exit %d: %q", after.ExitCode, after.Output)
	}
	// Re-preparing must bring the drill back to the failing state
	// (environment reset button must work).
	if err := labops.Prepare(ctx, rt, ref, d.SetupScript); err != nil {
		return fmt.Errorf("re-prepare: %w", err)
	}
	again, err := labops.RunScript(ctx, rt, ref, d.VerifyScript, labops.VerifyTimeout)
	if err != nil {
		return fmt.Errorf("verify (after reset): %w", err)
	}
	if again.Passed() {
		return fmt.Errorf("reset does not restore the unsolved state")
	}
	return nil
}
