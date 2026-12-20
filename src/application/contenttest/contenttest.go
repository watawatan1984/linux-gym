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

// RunDrills runs the check for every drill whose id matches filter ("" = all).
func RunDrills(ctx context.Context, rt sandbox.Runtime, ref sandbox.Ref, cat *content.Catalog, filter string) []Report {
	ids := make([]string, 0, len(cat.Drills))
	for id := range cat.Drills {
		if filter == "" || strings.Contains(id, filter) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	out := make([]Report, 0, len(ids))
	for _, id := range ids {
		start := time.Now()
		r := Report{ID: id}
		if err := checkDrill(ctx, rt, ref, cat.Drills[id]); err != nil {
			r.Problem = err.Error()
		} else {
			r.OK = true
		}
		r.Duration = time.Since(start)
		out = append(out, r)
	}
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
