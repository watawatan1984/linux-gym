package app

import (
	"context"
	"fmt"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/cmdline"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/srs"
)

// maxReflexElapsed caps the time of one answer: a learner who left the
// screen open must not add hours to the study time.
const maxReflexElapsed = 2 * time.Minute

// ReflexCount counts the cards of one class by state.
type ReflexCount struct {
	Total    int `json:"total"`
	Mastered int `json:"mastered"`
	Learning int `json:"learning"`
	Due      int `json:"due"` // reflexes whose review day has come
}

// ReflexCommand is the state of the cards that train one command.
type ReflexCommand struct {
	Command  string        `json:"command"`
	Level    content.Level `json:"level"`
	Total    int           `json:"total"`
	Mastered int           `json:"mastered"`
	Streak   int           `json:"streak"`  // answers in a row, summed over the cards
	BestMs   int           `json:"best_ms"` // fastest unaided answer, 0 = none
	Passed   int           `json:"passed"`
}

// ReflexOverview is the reflex training start screen.
type ReflexOverview struct {
	Level       content.Level                 `json:"level"`
	Levels      map[content.Level]ReflexCount `json:"levels"`
	Commands    []ReflexCommand               `json:"commands"`
	StreakGoal  int                           `json:"streak_goal"`
	TodaySolved int                           `json:"today_solved"`
	DailyGoal   int                           `json:"daily_goal"`
}

// ReflexPrompt is one wording of a card, without its answer.
type ReflexPrompt struct {
	Variant  int    `json:"variant"`
	Prompt   string `json:"prompt"`
	TargetMs int    `json:"target_ms"`
}

// ReflexCardView is a card as the learner sees it before answering.
type ReflexCardView struct {
	ID       string         `json:"id"`
	Streak   int            `json:"streak"`
	Mastered bool           `json:"mastered"`
	Prompts  []ReflexPrompt `json:"prompts"`
}

// ReflexRound is a round of cards of one class.
type ReflexRound struct {
	Level      content.Level    `json:"level"`
	StreakGoal int              `json:"streak_goal"`
	Cards      []ReflexCardView `json:"cards"`
}

// ReflexAnswer is one typed line.
type ReflexAnswer struct {
	Variant   int    `json:"variant"`
	Input     string `json:"input"`
	ElapsedMs int    `json:"elapsed_ms"`
}

// ReflexResult is the outcome of an answer or of looking at the answer.
type ReflexResult struct {
	Correct     bool   `json:"correct"`
	Verdict     string `json:"verdict"`
	Counted     bool   `json:"counted"` // correct and unaided
	Fast        bool   `json:"fast"`    // counted within the target time
	Answer      string `json:"answer"`
	Explain     string `json:"explain"`
	Streak      int    `json:"streak"`
	Mastered    bool   `json:"mastered"`
	BestMs      int    `json:"best_ms"`
	TodaySolved int    `json:"today_solved"`
}

func (s *Service) reflexCounts(ctx context.Context, userID int64) (map[content.Level]ReflexCount, error) {
	prog, err := s.store.ReflexProgress(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	out := map[content.Level]ReflexCount{}
	for _, c := range s.catalog.Get().Reflex {
		n := out[c.Level]
		n.Total++
		if p, ok := prog[c.ID]; ok {
			if p.Mastered() {
				n.Mastered++
				if !p.NextReviewAt.After(now) {
					n.Due++
				}
			} else {
				n.Learning++
			}
		}
		out[c.Level] = n
	}
	return out, nil
}

// ReflexOverview returns the learner's reflex progress per class and command.
func (s *Service) ReflexOverview(ctx context.Context, user ports.User) (ReflexOverview, error) {
	v := ReflexOverview{StreakGoal: srs.MasteryStreak, DailyGoal: user.DailyGoalCount, Commands: []ReflexCommand{}}
	var err error
	if v.Level, err = drillLevel(user, ""); err != nil {
		return v, err
	}
	if v.Levels, err = s.reflexCounts(ctx, user.ID); err != nil {
		return v, err
	}
	prog, err := s.store.ReflexProgress(ctx, user.ID)
	if err != nil {
		return v, err
	}
	type key struct {
		level   content.Level
		command string
	}
	at := map[key]int{}
	for _, c := range s.catalog.Get().Reflex {
		k := key{c.Level, c.Command}
		i, ok := at[k]
		if !ok {
			i = len(v.Commands)
			at[k] = i
			v.Commands = append(v.Commands, ReflexCommand{Command: c.Command, Level: c.Level})
		}
		r := &v.Commands[i]
		r.Total++
		p := prog[c.ID]
		r.Streak += p.Streak
		r.Passed += p.PassCount
		if p.Mastered() {
			r.Mastered++
		}
		if p.BestMs > 0 && (r.BestMs == 0 || p.BestMs < r.BestMs) {
			r.BestMs = p.BestMs
		}
	}
	v.TodaySolved, err = s.todaySolved(ctx, user.ID)
	return v, err
}

func (s *Service) todaySolved(ctx context.Context, userID int64) (int, error) {
	stats, err := s.store.DailyStats(ctx, userID, s.today(), s.today())
	if err != nil || len(stats) == 0 {
		return 0, err
	}
	return stats[0].DrillsSolvedCount, nil
}

// StartReflexRound picks the cards of the next round from one class. The
// round itself holds no server state: every answer updates the card.
func (s *Service) StartReflexRound(ctx context.Context, user ports.User, asked string) (ReflexRound, error) {
	level, err := drillLevel(user, asked)
	if err != nil {
		return ReflexRound{}, err
	}
	prog, err := s.store.ReflexProgress(ctx, user.ID)
	if err != nil {
		return ReflexRound{}, err
	}
	byID := map[string]*content.ReflexCard{}
	var ids []string
	for _, c := range s.catalog.Get().Reflex {
		if c.Level == level {
			byID[c.ID] = c
			ids = append(ids, c.ID)
		}
	}
	picked := srs.ComposeReflexRound(ids, prog, s.clock.Now(), srs.ReflexRoundSize)
	if len(picked) == 0 {
		return ReflexRound{}, fmt.Errorf("%w: no reflex cards available", ErrNotFound)
	}
	if string(level) != user.DrillLevel {
		if err := s.store.SetDrillLevel(ctx, user.ID, string(level), s.clock.Now()); err != nil {
			return ReflexRound{}, err
		}
	}
	round := ReflexRound{Level: level, StreakGoal: srs.MasteryStreak}
	for _, id := range picked {
		c, p := byID[id], prog[id]
		v := ReflexCardView{ID: id, Streak: p.Streak, Mastered: p.Mastered()}
		// Continue with the wording after the last one that was used.
		first := p.PassCount + p.FailCount
		for i := range c.Count() {
			n := (first + i) % c.Count()
			w := c.Variant(n)
			v.Prompts = append(v.Prompts, ReflexPrompt{Variant: n, Prompt: w.Prompt, TargetMs: int(w.Target().Milliseconds())})
		}
		round.Cards = append(round.Cards, v)
	}
	s.metrics.Inc("linuxgym_reflex_rounds_total", "level", string(level))
	return round, nil
}

func (s *Service) reflexVariant(cardID string, variant int) (content.ReflexVariant, error) {
	c, err := s.catalog.Get().ReflexCard(cardID)
	if err != nil {
		return content.ReflexVariant{}, fmt.Errorf("%w: reflex card", ErrNotFound)
	}
	if variant < 0 || variant >= c.Count() {
		return content.ReflexVariant{}, fmt.Errorf("%w: unknown wording", ErrBadRequest)
	}
	return c.Variant(variant), nil
}

// AnswerReflex grades one typed line and updates the card. An unaided right
// answer counts towards today's 千本ノック.
func (s *Service) AnswerReflex(ctx context.Context, user ports.User, cardID string, a ReflexAnswer) (ReflexResult, error) {
	v, err := s.reflexVariant(cardID, a.Variant)
	if err != nil {
		return ReflexResult{}, err
	}
	if a.ElapsedMs < 0 || len(a.Input) > cmdline.MaxLen {
		return ReflexResult{}, fmt.Errorf("%w: invalid answer", ErrBadRequest)
	}
	elapsed := min(a.ElapsedMs, int(maxReflexElapsed.Milliseconds()))
	verdict := cmdline.Check(a.Input, v.Accept)
	res := ReflexResult{Correct: verdict == cmdline.Correct, Verdict: verdict.String(), Answer: v.Accept[0], Explain: v.Explain}
	target := int(v.Target().Milliseconds())
	err = s.updateReflex(ctx, user.ID, cardID, &res, func(p srs.ReflexProgress, now time.Time) srs.ReflexProgress {
		n, counted := srs.ApplyReflex(p, srs.ReflexOutcome{Correct: res.Correct, ElapsedMs: elapsed, TargetMs: target}, now)
		res.Counted, res.Fast = counted, counted && elapsed <= target
		return n
	}, elapsed)
	if err == nil {
		s.metrics.Inc("linuxgym_reflex_answers_total", "verdict", res.Verdict)
	}
	return res, err
}

// RevealReflex shows the answer: the learner types it once before the card
// counts again.
func (s *Service) RevealReflex(ctx context.Context, user ports.User, cardID string, variant int) (ReflexResult, error) {
	v, err := s.reflexVariant(cardID, variant)
	if err != nil {
		return ReflexResult{}, err
	}
	res := ReflexResult{Verdict: "revealed", Answer: v.Accept[0], Explain: v.Explain}
	err = s.updateReflex(ctx, user.ID, cardID, &res, srs.RevealReflex, 0)
	return res, err
}

// updateReflex applies change to one card in a transaction, so answers sent
// at the same time (two tabs) are counted one after the other.
func (s *Service) updateReflex(ctx context.Context, userID int64, cardID string, res *ReflexResult, change func(srs.ReflexProgress, time.Time) srs.ReflexProgress, elapsedMs int) error {
	now := s.clock.Now()
	err := s.store.WithTx(ctx, func(tx ports.Store) error {
		all, err := tx.ReflexProgress(ctx, userID)
		if err != nil {
			return err
		}
		p, ok := all[cardID]
		if !ok {
			p = srs.ReflexProgress{CardID: cardID, Box: srs.MinBox}
		}
		p = change(p, now)
		res.Streak, res.Mastered, res.BestMs = p.Streak, p.Mastered(), p.BestMs
		if err := tx.UpsertReflexProgress(ctx, userID, p); err != nil {
			return err
		}
		if !res.Counted {
			return nil
		}
		return tx.AddDailyStat(ctx, userID, s.today(), 1, 0, (elapsedMs+999)/1000)
	})
	if err != nil {
		return err
	}
	res.TodaySolved, err = s.todaySolved(ctx, userID)
	return err
}
