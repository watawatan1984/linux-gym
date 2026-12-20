// Package srs implements the Leitner-box spaced repetition rules from the
// product spec (docs/linux_dojo.md §3.2, §5.2) as pure functions.
package srs

import (
	"sort"
	"time"
)

// MinBox and MaxBox bound the Leitner box level.
const (
	MinBox = 1
	MaxBox = 5
)

// intervals maps a box level to the review interval after landing in it.
var intervals = map[int]time.Duration{
	1: 24 * time.Hour,
	2: 2 * 24 * time.Hour,
	3: 5 * 24 * time.Hour,
	4: 14 * 24 * time.Hour,
	5: 30 * 24 * time.Hour,
}

// HeldInterval is used when a drill is passed but not "cleanly".
const HeldInterval = 2 * 24 * time.Hour

// Progress is a learner's state for one drill.
type Progress struct {
	ContentID       string
	Box             int
	PassCount       int
	FailCount       int
	BestTimeSec     int // 0 = no successful time recorded
	NextReviewAt    time.Time
	LastAttemptedAt time.Time
}

// Outcome is the result of one presentation of a drill.
type Outcome struct {
	Passed bool
	// FirstTry is true when the drill passed on the first verify of this
	// presentation (no failed verify before it).
	FirstTry     bool
	HintUsed     bool
	ElapsedSec   int
	EstimatedSec int
	Skipped      bool
}

// Clean reports whether the outcome qualifies for promotion: passed on the
// first try, without hints and within the estimated time.
func (o Outcome) Clean() bool {
	return o.Passed && !o.Skipped && o.FirstTry && !o.HintUsed && (o.EstimatedSec <= 0 || o.ElapsedSec <= o.EstimatedSec)
}

// Apply returns the progress after an outcome. It never mutates p.
//
//   - clean pass: box+1 (max 5), next review after that box's interval
//   - other pass: box unchanged, next review in 2 days
//   - fail/skip:  box reset to 1, next review in 1 day
func Apply(p Progress, o Outcome, now time.Time) Progress {
	n := p
	if n.Box < MinBox {
		n.Box = MinBox
	}
	n.LastAttemptedAt = now
	switch {
	case o.Passed && !o.Skipped && o.Clean():
		n.PassCount++
		if n.Box < MaxBox {
			n.Box++
		}
		n.NextReviewAt = now.Add(intervals[n.Box])
	case o.Passed && !o.Skipped:
		n.PassCount++
		n.NextReviewAt = now.Add(HeldInterval)
	default:
		n.FailCount++
		n.Box = MinBox
		n.NextReviewAt = now.Add(intervals[MinBox])
	}
	if o.Passed && !o.Skipped && o.ElapsedSec > 0 && (n.BestTimeSec == 0 || o.ElapsedSec < n.BestTimeSec) {
		n.BestTimeSec = o.ElapsedSec
	}
	return n
}

// Candidate is a drill that may be scheduled.
type Candidate struct {
	ID         string
	Difficulty int
}

// ComposeSet picks size drills: ~70% due reviews (weakest first) and ~30%
// new drills (easiest first). Shortfalls in one pool are filled from the
// other, then from reviewed-but-not-due drills (soonest due first), so a set
// is always as full as the catalog allows. The result is deterministic.
func ComposeSet(all []Candidate, progress map[string]Progress, now time.Time, size int) []string {
	if size <= 0 {
		return nil
	}
	var due, fresh, notDue []Candidate
	for _, c := range all {
		p, seen := progress[c.ID]
		switch {
		case !seen:
			fresh = append(fresh, c)
		case !p.NextReviewAt.After(now):
			due = append(due, c)
		default:
			notDue = append(notDue, c)
		}
	}
	sort.SliceStable(due, func(i, j int) bool {
		a, b := progress[due[i].ID], progress[due[j].ID]
		if a.Box != b.Box {
			return a.Box < b.Box
		}
		if !a.NextReviewAt.Equal(b.NextReviewAt) {
			return a.NextReviewAt.Before(b.NextReviewAt)
		}
		return due[i].ID < due[j].ID
	})
	sort.SliceStable(fresh, func(i, j int) bool {
		if fresh[i].Difficulty != fresh[j].Difficulty {
			return fresh[i].Difficulty < fresh[j].Difficulty
		}
		return fresh[i].ID < fresh[j].ID
	})
	sort.SliceStable(notDue, func(i, j int) bool {
		a, b := progress[notDue[i].ID], progress[notDue[j].ID]
		if !a.NextReviewAt.Equal(b.NextReviewAt) {
			return a.NextReviewAt.Before(b.NextReviewAt)
		}
		return notDue[i].ID < notDue[j].ID
	})

	wantReview := (size*7 + 5) / 10 // round(size*0.7)
	wantNew := size - wantReview

	take := func(src []Candidate, n int) ([]string, []Candidate) {
		if n > len(src) {
			n = len(src)
		}
		ids := make([]string, 0, n)
		for _, c := range src[:n] {
			ids = append(ids, c.ID)
		}
		return ids, src[n:]
	}
	reviewIDs, due := take(due, wantReview)
	newIDs, fresh := take(fresh, wantNew)
	out := append(reviewIDs, newIDs...)
	if missing := size - len(out); missing > 0 {
		more, rest := take(due, missing)
		due = rest
		out = append(out, more...)
	}
	if missing := size - len(out); missing > 0 {
		more, _ := take(fresh, missing)
		out = append(out, more...)
	}
	if missing := size - len(out); missing > 0 {
		more, _ := take(notDue, missing)
		out = append(out, more...)
	}
	return out
}
