package unit_test

import (
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/domain/srs"
)

var t0 = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)

func TestSRSApply(t *testing.T) {
	day := 24 * time.Hour
	cases := []struct {
		name     string
		box      int
		o        srs.Outcome
		wantBox  int
		wantNext time.Duration
	}{
		{"clean pass promotes", 1, srs.Outcome{Passed: true, FirstTry: true, ElapsedSec: 20, EstimatedSec: 30}, 2, 2 * day},
		{"clean pass to box 3", 2, srs.Outcome{Passed: true, FirstTry: true}, 3, 5 * day},
		{"box 4 interval", 3, srs.Outcome{Passed: true, FirstTry: true}, 4, 14 * day},
		{"box 5 interval", 4, srs.Outcome{Passed: true, FirstTry: true}, 5, 30 * day},
		{"box capped at 5", 5, srs.Outcome{Passed: true, FirstTry: true}, 5, 30 * day},
		{"hint holds the box", 3, srs.Outcome{Passed: true, FirstTry: true, HintUsed: true}, 3, 2 * day},
		{"over time holds the box", 3, srs.Outcome{Passed: true, FirstTry: true, ElapsedSec: 31, EstimatedSec: 30}, 3, 2 * day},
		{"pass after failures holds", 4, srs.Outcome{Passed: true, FirstTry: false}, 4, 2 * day},
		{"skip resets", 5, srs.Outcome{Skipped: true}, 1, 1 * day},
		{"fail resets", 3, srs.Outcome{Passed: false}, 1, 1 * day},
		{"zero box normalised", 0, srs.Outcome{Passed: true, FirstTry: true}, 2, 2 * day},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := srs.Apply(srs.Progress{ContentID: "x", Box: c.box}, c.o, t0)
			if p.Box != c.wantBox {
				t.Errorf("box = %d, want %d", p.Box, c.wantBox)
			}
			if got := p.NextReviewAt.Sub(t0); got != c.wantNext {
				t.Errorf("next = %s, want %s", got, c.wantNext)
			}
		})
	}
}

func TestSRSApplyCountsAndBestTime(t *testing.T) {
	p := srs.Progress{ContentID: "x", Box: 1}
	p = srs.Apply(p, srs.Outcome{Passed: true, FirstTry: true, ElapsedSec: 40}, t0)
	p = srs.Apply(p, srs.Outcome{Passed: true, ElapsedSec: 25}, t0)
	p = srs.Apply(p, srs.Outcome{Passed: true, ElapsedSec: 60}, t0)
	p = srs.Apply(p, srs.Outcome{Skipped: true, ElapsedSec: 5}, t0)
	if p.PassCount != 3 || p.FailCount != 1 || p.BestTimeSec != 25 {
		t.Fatalf("got %+v", p)
	}
}

func TestComposeSetRatioAndOrder(t *testing.T) {
	var all []srs.Candidate
	prog := map[string]srs.Progress{}
	for i := 0; i < 20; i++ {
		id := string(rune('a'+i)) + "-review"
		all = append(all, srs.Candidate{ID: id, Difficulty: 1})
		prog[id] = srs.Progress{ContentID: id, Box: 1 + i%5, NextReviewAt: t0.Add(-time.Hour * time.Duration(i+1))}
	}
	for i := 0; i < 20; i++ {
		all = append(all, srs.Candidate{ID: string(rune('a'+i)) + "-new", Difficulty: 1 + i%3})
	}
	got := srs.ComposeSet(all, prog, t0, 10)
	if len(got) != 10 {
		t.Fatalf("len = %d", len(got))
	}
	reviews, news := 0, 0
	for _, id := range got[:7] {
		if prog[id].Box != 0 {
			reviews++
		}
	}
	for _, id := range got[7:] {
		if _, ok := prog[id]; !ok {
			news++
		}
	}
	if reviews != 7 || news != 3 {
		t.Fatalf("want 7 reviews + 3 new, got %d + %d: %v", reviews, news, got)
	}
	// Weakest (lowest box) reviews first.
	if prog[got[0]].Box != 1 {
		t.Fatalf("first review should be box 1, got %d", prog[got[0]].Box)
	}
	// New drills: easiest first.
	if got[7] != "a-new" {
		t.Fatalf("first new drill = %s", got[7])
	}
}

func TestComposeSetFillsShortfalls(t *testing.T) {
	all := []srs.Candidate{{ID: "n1", Difficulty: 1}, {ID: "n2", Difficulty: 2}, {ID: "r1"}, {ID: "later"}}
	prog := map[string]srs.Progress{
		"r1":    {Box: 2, NextReviewAt: t0.Add(-time.Hour)},
		"later": {Box: 5, NextReviewAt: t0.Add(48 * time.Hour)},
	}
	got := srs.ComposeSet(all, prog, t0, 10)
	if len(got) != 4 {
		t.Fatalf("expected the whole catalog (4), got %v", got)
	}
	if got[len(got)-1] != "later" {
		t.Fatalf("not-due drills must come last, got %v", got)
	}
	seen := map[string]bool{}
	for _, id := range got {
		if seen[id] {
			t.Fatalf("duplicate %s in %v", id, got)
		}
		seen[id] = true
	}
	if srs.ComposeSet(all, prog, t0, 0) != nil {
		t.Fatal("size 0 must return nil")
	}
}

func TestComposeSetDeterministic(t *testing.T) {
	all := []srs.Candidate{{ID: "c"}, {ID: "a"}, {ID: "b"}}
	a := srs.ComposeSet(all, nil, t0, 3)
	b := srs.ComposeSet([]srs.Candidate{{ID: "b"}, {ID: "c"}, {ID: "a"}}, nil, t0, 3)
	if len(a) != 3 || a[0] != b[0] || a[1] != b[1] || a[2] != b[2] {
		t.Fatalf("not deterministic: %v vs %v", a, b)
	}
}
