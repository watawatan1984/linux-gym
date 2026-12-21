package unit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/bench"
)

func TestBenchSummarizeNearestRank(t *testing.T) {
	var d []time.Duration
	for i := 1; i <= 20; i++ {
		d = append(d, time.Duration(i)*time.Millisecond)
	}
	s := bench.Summarize("op", d)
	if s.N != 20 || s.MinMS != 1 || s.P50MS != 10 || s.P95MS != 19 || s.MaxMS != 20 {
		t.Fatalf("summary %+v", s)
	}
	if e := bench.Summarize("none", nil); e.N != 0 || e.P95MS != 0 {
		t.Fatalf("empty summary %+v", e)
	}
}

func TestBenchRecorderCountsErrorsSeparately(t *testing.T) {
	r := bench.NewRecorder()
	_ = r.Time("a", func() error { return nil })
	_ = r.Time("a", func() error { return errors.New("boom") })
	_ = r.Time("b", func() error { return nil })
	st := r.Stats()
	if len(st) != 2 || st[0].Name != "a" || st[0].N != 1 || st[0].Errors != 1 || st[0].FirstError != "boom" || st[1].Name != "b" {
		t.Fatalf("stats %+v", st)
	}
}

func TestBenchDrillRoundDrivesTheRealService(t *testing.T) {
	e := newEnv(t, nil)
	rec := bench.NewRecorder()
	if err := bench.DrillRound(context.Background(), rec, e.svc, e.drill, testCatalog(), e.user, "drill", 0, 2); err != nil {
		t.Fatal(err)
	}
	got := map[string]bench.Stat{}
	for _, s := range rec.Stats() {
		got[s.Name] = s
	}
	for _, name := range []string{"drill.start_set", "drill.terminal_open", "drill.verify_fail", "drill.skip_next", "drill.reset", "drill.end_set"} {
		if got[name].N == 0 || got[name].Errors != 0 {
			t.Errorf("%s: %+v", name, got[name])
		}
	}
	if e.drill.count() != 0 {
		t.Fatal("the round must end its drill set")
	}
}
