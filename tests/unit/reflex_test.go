package unit_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/srs"
)

const day = 24 * time.Hour

func TestReflexMasteryNeedsThreeFastAnswersInARow(t *testing.T) {
	fast, slow, wrong := srs.ReflexOutcome{Correct: true, ElapsedMs: 3000, TargetMs: 4000}, srs.ReflexOutcome{Correct: true, ElapsedMs: 4001, TargetMs: 4000}, srs.ReflexOutcome{ElapsedMs: 1000, TargetMs: 4000}
	p, now := srs.ReflexProgress{CardID: "x"}, t0
	step := func(o srs.ReflexOutcome, streak int, counted bool) {
		t.Helper()
		var c bool
		now = now.Add(20 * time.Second)
		if p, c = srs.ApplyReflex(p, o, now); p.Streak != streak || c != counted {
			t.Fatalf("streak %d counted %v, want %d %v", p.Streak, c, streak, counted)
		}
	}
	step(fast, 1, true)
	step(slow, 1, true) // right but slow: no progress, no loss
	step(fast, 2, true)
	step(wrong, 0, false)
	step(fast, 0, false) // retyped from the shown answer
	step(fast, 1, true)
	step(fast, 2, true)
	if p.Mastered() {
		t.Fatal("two in a row is not a reflex")
	}
	step(fast, 3, true)
	if !p.Mastered() || p.Box != 2 || !p.NextReviewAt.Equal(now.Add(2*day)) {
		t.Fatalf("mastered: %+v", p)
	}
	// Practising again before the review does not raise the box.
	step(fast, 3, true)
	if p.Box != 2 {
		t.Fatalf("box rose to %d without a review", p.Box)
	}
	// Reviews on the due day: 5, 14, then 30 days.
	for _, want := range []time.Duration{5 * day, 14 * day, 30 * day, 30 * day} {
		now = p.NextReviewAt
		step(fast, 3, true)
		if got := p.NextReviewAt.Sub(now); got != want {
			t.Fatalf("next review after %s, want %s", got, want)
		}
	}
	// A slow review keeps the reflex but brings it back in two days.
	now = p.NextReviewAt
	step(slow, 3, true)
	if got := p.NextReviewAt.Sub(now); got != 2*day {
		t.Fatalf("slow review: next in %s", got)
	}
	// Forgetting it starts over.
	step(wrong, 0, false)
	if p.Mastered() || p.Box != 1 {
		t.Fatalf("forgotten: %+v", p)
	}
	if p.BestMs != 3000 {
		t.Fatalf("best = %d", p.BestMs)
	}
}

func TestReflexShownAnswerStopsCountingAsHelp(t *testing.T) {
	fast := srs.ReflexOutcome{Correct: true, ElapsedMs: 1000, TargetMs: 4000}
	p := srs.RevealReflex(srs.ReflexProgress{CardID: "x"}, t0)
	if _, counted := srs.ApplyReflex(p, fast, t0.Add(time.Minute)); counted {
		t.Error("typing right after looking counted")
	}
	// The learner closed the page and comes back the next day.
	if n, counted := srs.ApplyReflex(p, fast, t0.Add(day)); !counted || n.Streak != 1 {
		t.Errorf("an answer from memory the next day must count: %+v", n)
	}
}

func TestReflexRoundComposition(t *testing.T) {
	ids := strings.Fields("due1 due2 due3 due4 learn1 learn2 learn3 rest1 new1 new2 new3 new4 new5 new6")
	prog := map[string]srs.ReflexProgress{}
	for i, id := range ids {
		switch {
		case strings.HasPrefix(id, "due"):
			prog[id] = srs.ReflexProgress{CardID: id, Streak: 3, NextReviewAt: t0.Add(-time.Duration(10-i) * time.Hour)}
		case strings.HasPrefix(id, "learn"):
			prog[id] = srs.ReflexProgress{CardID: id, Streak: 6 - i, LastAttemptedAt: t0}
		case strings.HasPrefix(id, "rest"):
			prog[id] = srs.ReflexProgress{CardID: id, Streak: 3, NextReviewAt: t0.Add(day)}
		}
	}
	got := strings.Join(srs.ComposeReflexRound(ids, prog, t0, 8), " ")
	if want := "due1 due2 due3 learn3 learn2 learn1 new1 new2"; got != want {
		t.Fatalf("round = %s, want %s", got, want)
	}
	if n := len(srs.ComposeReflexRound(ids[:3], prog, t0, 8)); n != 3 {
		t.Fatalf("a small class gives %d cards", n)
	}
	// When everything is a reflex the round is still not empty.
	if n := len(srs.ComposeReflexRound([]string{"rest1"}, prog, t0, 8)); n != 1 {
		t.Fatalf("nothing due gives %d cards", n)
	}
}

func TestReflexRoundAndAnswers(t *testing.T) {
	e, ctx := newEnv(t, nil), context.Background()
	r, err := e.svc.StartReflexRound(ctx, e.user, "beginner")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Cards) != 8 || r.StreakGoal != 3 || len(r.Cards[0].Prompts) != 2 {
		t.Fatalf("round: %+v", r)
	}
	card, p := r.Cards[0].ID, r.Cards[0].Prompts[0]
	if p.TargetMs != 2000+300*len("cat onea") {
		t.Errorf("target = %d", p.TargetMs)
	}
	ans := func(variant int, input string, ms int) app.ReflexResult {
		t.Helper()
		e.clock.add(5 * time.Second)
		res, err := e.svc.AnswerReflex(ctx, e.user, card, app.ReflexAnswer{Variant: variant, Input: input, ElapsedMs: ms})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if res := ans(0, "cat  onea ", 2000); !res.Correct || !res.Fast || res.Streak != 1 || res.TodaySolved != 1 {
		t.Fatalf("first: %+v", res)
	}
	// The answer of the other wording is wrong here.
	res := ans(0, "cat twoa", 2000)
	if res.Correct || res.Verdict != "wrong_args" || res.Answer != "cat onea" || res.Streak != 0 || res.TodaySolved != 1 {
		t.Fatalf("wrong wording: %+v", res)
	}
	if res := ans(0, "cat onea", 2000); !res.Correct || res.Counted || res.TodaySolved != 1 {
		t.Fatalf("retyping must not count: %+v", res)
	}
	for i := 1; i <= 3; i++ {
		if res = ans(1, "cat twoa", 1500); res.Streak != i || res.TodaySolved != 1+i {
			t.Fatalf("answer %d: %+v", i, res)
		}
	}
	if !res.Mastered || res.BestMs != 1500 {
		t.Fatalf("mastered: %+v", res)
	}
	if res, err = e.svc.RevealReflex(ctx, e.user, r.Cards[1].ID, 0); err != nil || res.Answer != "cat oneb" || res.Streak != 0 {
		t.Fatalf("reveal: %+v %v", res, err)
	}
	o, err := e.svc.ReflexOverview(ctx, e.user)
	if err != nil {
		t.Fatal(err)
	}
	if n := o.Levels[content.LevelBeginner]; n.Total != 10 || n.Mastered != 1 || n.Learning != 1 || n.Due != 0 {
		t.Errorf("overview: %+v", n)
	}
	if len(o.Commands) != 3 || o.Commands[0].Command != "cat" || o.Commands[0].BestMs != 1500 || o.Commands[0].Mastered != 1 || o.TodaySolved != 4 {
		t.Errorf("commands: %+v today %d", o.Commands, o.TodaySolved)
	}
	// Another learner's cards are untouched.
	if o, _ := e.svc.ReflexOverview(ctx, e.newUser(t, "bob")); o.Levels[content.LevelBeginner].Learning != 0 || o.TodaySolved != 0 {
		t.Errorf("bob: %+v", o)
	}
}

func TestReflexRejectsBadRequests(t *testing.T) {
	e, ctx := newEnv(t, nil), context.Background()
	for name, c := range map[string]struct {
		card string
		a    app.ReflexAnswer
		want error
	}{
		"unknown card":     {"rx-none", app.ReflexAnswer{Input: "ls"}, app.ErrNotFound},
		"unknown wording":  {"rx-cat-a", app.ReflexAnswer{Variant: 2, Input: "ls"}, app.ErrBadRequest},
		"negative wording": {"rx-cat-a", app.ReflexAnswer{Variant: -1, Input: "ls"}, app.ErrBadRequest},
		"negative time":    {"rx-cat-a", app.ReflexAnswer{Input: "ls", ElapsedMs: -1}, app.ErrBadRequest},
		"too long":         {"rx-cat-a", app.ReflexAnswer{Input: strings.Repeat("a", 5000)}, app.ErrBadRequest},
	} {
		if _, err := e.svc.AnswerReflex(ctx, e.user, c.card, c.a); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := e.svc.StartReflexRound(ctx, e.user, "expert"); !errors.Is(err, app.ErrBadRequest) {
		t.Errorf("unknown class: %v", err)
	}
	if prog, _ := e.store.ReflexProgress(ctx, e.user.ID); len(prog) != 0 {
		t.Errorf("refused requests left progress: %+v", prog)
	}
}

// TestReflexConcurrentAnswers sends answers from two tabs at once: none is
// lost and none is counted twice.
func TestReflexConcurrentAnswers(t *testing.T) {
	e, ctx := newEnv(t, nil), context.Background()
	const n = 24
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(u ports.User) {
			defer wg.Done()
			_, err := e.svc.AnswerReflex(ctx, u, "rx-cat-a", app.ReflexAnswer{Input: "cat onea", ElapsedMs: 1000})
			errs <- err
		}(e.user)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	prog, _ := e.store.ReflexProgress(ctx, e.user.ID)
	o, _ := e.svc.ReflexOverview(ctx, e.user)
	if p := prog["rx-cat-a"]; p.PassCount != n || p.Streak != 3 || o.TodaySolved != n {
		t.Fatalf("progress %+v today %d", p, o.TodaySolved)
	}
}
