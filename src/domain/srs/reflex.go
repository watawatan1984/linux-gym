package srs

import (
	"sort"
	"time"
)

// MasteryStreak is how many fast, unaided answers in a row make a card a
// reflex.
const MasteryStreak = 3

// Round limits (specs/feature-specs/20261225-reflex.md).
const (
	ReflexRoundSize   = 8
	reflexMaxReviews  = 3
	reflexMaxLearning = 6 // leaves room for new cards while others are in progress
	// answerMemory is how long a shown answer still counts as help.
	answerMemory = 10 * time.Minute
)

// ReflexProgress is a learner's state for one reflex card.
type ReflexProgress struct {
	CardID    string
	Box       int
	Streak    int
	PassCount int
	FailCount int
	BestMs    int // 0 = never answered unaided
	LastMs    int
	// AnswerShown means the learner saw the answer and has to type it once
	// before the card counts again.
	AnswerShown     bool
	NextReviewAt    time.Time
	LastAttemptedAt time.Time
}

// Mastered reports whether the card is a reflex.
func (p ReflexProgress) Mastered() bool { return p.Streak >= MasteryStreak }

// ReflexOutcome is one typed answer.
type ReflexOutcome struct {
	Correct   bool
	ElapsedMs int
	TargetMs  int
}

// ApplyReflex returns the progress after one answer and whether the answer
// counts (correct and unaided).
func ApplyReflex(p ReflexProgress, o ReflexOutcome, now time.Time) (ReflexProgress, bool) {
	n := p
	if n.Box < MinBox {
		n.Box = MinBox
	}
	n.LastAttemptedAt = now
	if !o.Correct {
		return forget(n, now), false
	}
	if n.AnswerShown {
		n.AnswerShown = false
		if now.Sub(p.LastAttemptedAt) < answerMemory {
			return n, false // typed from the shown answer: practice, not recall
		}
	}
	n.PassCount++
	n.LastMs = o.ElapsedMs
	if n.BestMs == 0 || o.ElapsedMs < n.BestMs {
		n.BestMs = o.ElapsedMs
	}
	was := p.Mastered()
	if o.ElapsedMs > o.TargetMs {
		if was {
			n.NextReviewAt = now.Add(HeldInterval)
		}
		return n, true
	}
	// A reflex is only promoted when its review is due; extra practice does
	// not push it through the boxes in one day.
	n.Streak = min(n.Streak+1, MasteryStreak)
	if n.Mastered() && (!was || !p.NextReviewAt.After(now)) {
		n.Box = min(n.Box+1, MaxBox)
		n.NextReviewAt = now.Add(intervals[n.Box])
	}
	return n, true
}

// RevealReflex records that the learner looked at the answer.
func RevealReflex(p ReflexProgress, now time.Time) ReflexProgress {
	p.LastAttemptedAt = now
	return forget(p, now)
}

func forget(p ReflexProgress, now time.Time) ReflexProgress {
	p.FailCount++
	p.Box, p.Streak, p.AnswerShown, p.NextReviewAt = MinBox, 0, true, now
	return p
}

// ComposeReflexRound picks up to size cards from ids (one class, in serving
// order): reflexes due for review, cards in progress (weakest first), then
// new cards. Reflexes that are not due come last, only to fill the round.
func ComposeReflexRound(ids []string, progress map[string]ReflexProgress, now time.Time, size int) []string {
	var due, learning, fresh, rest []string
	for _, id := range ids {
		p, seen := progress[id]
		switch {
		case !seen:
			fresh = append(fresh, id)
		case !p.Mastered():
			learning = append(learning, id)
		case !p.NextReviewAt.After(now):
			due = append(due, id)
		default:
			rest = append(rest, id)
		}
	}
	by := func(list []string, less func(a, b ReflexProgress) bool) {
		sort.SliceStable(list, func(i, j int) bool { return less(progress[list[i]], progress[list[j]]) })
	}
	by(due, func(a, b ReflexProgress) bool { return a.NextReviewAt.Before(b.NextReviewAt) })
	by(learning, func(a, b ReflexProgress) bool {
		if a.Streak != b.Streak {
			return a.Streak < b.Streak
		}
		return a.LastAttemptedAt.Before(b.LastAttemptedAt)
	})
	by(rest, func(a, b ReflexProgress) bool { return a.LastAttemptedAt.Before(b.LastAttemptedAt) })
	var out []string
	take := func(src *[]string, n int) {
		n = min(n, len(*src), size-len(out))
		if n > 0 {
			out = append(out, (*src)[:n]...)
			*src = (*src)[n:]
		}
	}
	take(&due, reflexMaxReviews)
	take(&learning, reflexMaxLearning)
	take(&fresh, size)
	take(&learning, size)
	take(&due, size)
	take(&rest, size)
	return out
}
