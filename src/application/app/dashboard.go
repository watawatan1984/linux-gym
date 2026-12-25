package app

import (
	"context"
	"sort"
	"strings"

	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

// Dashboard is the home screen data.
type Dashboard struct {
	Username         string            `json:"username"`
	TodaySolved      int               `json:"today_solved"`
	DailyGoal        int               `json:"daily_goal"`
	StreakDays       int               `json:"streak_days"`
	DueReviews       int               `json:"due_reviews"`
	NewDrills        int               `json:"new_drills"`
	DrillLevel       content.Level     `json:"drill_level"`
	Levels           []LevelStat       `json:"levels"`
	WeakCategories   []CategoryStat    `json:"weak_categories"`
	Heatmap          []ports.DailyStat `json:"heatmap"`
	ActiveSession    *ActiveSessionRef `json:"active_session,omitempty"`
	ScenariosEnabled bool              `json:"scenarios_enabled"`
}

// LevelStat is the state of one 千本ノック class.
type LevelStat struct {
	Level  content.Level `json:"level"`
	Total  int           `json:"total"`
	Seen   int           `json:"seen"`
	Due    int           `json:"due"`
	AvgBox float64       `json:"avg_box"` // over the drills already seen
	Reflex ReflexCount   `json:"reflex"`
}

// CategoryStat is mastery per drill category.
type CategoryStat struct {
	Category string  `json:"category"`
	AvgBox   float64 `json:"avg_box"`
	Seen     int     `json:"seen"`
	Total    int     `json:"total"`
}

// ActiveSessionRef points the UI at a resumable session.
type ActiveSessionRef struct {
	ID             string `json:"id"`
	Mode           string `json:"mode"`
	Status         string `json:"status"`
	PracticeLesson string `json:"practice_lesson,omitempty"`
}

// SessionRef builds the resumable link metadata for a learner's active lab.
func SessionRef(l session.Session) ActiveSessionRef {
	ref := ActiveSessionRef{ID: l.ID, Mode: string(l.Mode), Status: string(l.Status)}
	if l.Mode == session.ModeSandbox {
		if _, ok := practiceFixtures[l.CurrentContentID]; ok {
			ref.PracticeLesson = l.CurrentContentID
		}
	}
	return ref
}

// Dashboard computes the home screen.
func (s *Service) Dashboard(ctx context.Context, user ports.User) (Dashboard, error) {
	now := s.clock.Now()
	loc := s.limits.Location
	d := Dashboard{Username: user.Username, DailyGoal: user.DailyGoalCount, ScenariosEnabled: s.ScenariosEnabled()}
	from := now.In(loc).AddDate(0, 0, -83).Format("2006-01-02")
	stats, err := s.store.DailyStats(ctx, user.ID, from, s.today())
	if err != nil {
		return d, err
	}
	d.Heatmap = stats
	byDate := map[string]ports.DailyStat{}
	for _, st := range stats {
		byDate[st.Date] = st
	}
	d.TodaySolved = byDate[s.today()].DrillsSolvedCount
	// Streak: consecutive days with activity ending today (or yesterday if
	// nothing has been done yet today).
	day := now.In(loc)
	if a := byDate[day.Format("2006-01-02")]; a.DrillsSolvedCount+a.ScenariosClearedCount == 0 {
		day = day.AddDate(0, 0, -1)
	}
	for {
		a, ok := byDate[day.Format("2006-01-02")]
		if !ok || a.DrillsSolvedCount+a.ScenariosClearedCount == 0 {
			break
		}
		d.StreakDays++
		day = day.AddDate(0, 0, -1)
	}
	prog, err := s.store.Progress(ctx, user.ID)
	if err != nil {
		return d, err
	}
	cat := s.catalog.Get()
	type agg struct{ sum, seen, total int }
	per := map[string]*agg{}
	type levelAgg struct{ sum, seen, total, due int }
	levels := map[content.Level]*levelAgg{}
	for _, l := range content.Levels {
		levels[l] = &levelAgg{}
	}
	for _, c := range content.DrillCategories {
		per[string(c)] = &agg{}
	}
	for _, dr := range cat.Drills {
		if dr.Status != content.StatusReady {
			continue
		}
		a := per[string(dr.Category)]
		a.total++
		l := levels[dr.Level()]
		l.total++
		p, ok := prog[dr.ID]
		if !ok {
			d.NewDrills++
			continue
		}
		a.seen++
		a.sum += p.Box
		l.seen++
		l.sum += p.Box
		if !p.NextReviewAt.After(now) {
			d.DueReviews++
			l.due++
		}
	}
	reflex, err := s.reflexCounts(ctx, user.ID)
	if err != nil {
		return d, err
	}
	for _, lv := range content.Levels {
		a := levels[lv]
		st := LevelStat{Level: lv, Total: a.total, Seen: a.seen, Due: a.due, Reflex: reflex[lv]}
		if a.seen > 0 {
			st.AvgBox = float64(a.sum) / float64(a.seen)
		}
		d.Levels = append(d.Levels, st)
	}
	if d.DrillLevel, err = drillLevel(user, ""); err != nil {
		return d, err
	}
	for c, a := range per {
		if a.total == 0 {
			continue
		}
		avg := 0.0
		if a.seen > 0 {
			avg = float64(a.sum) / float64(a.seen)
		}
		d.WeakCategories = append(d.WeakCategories, CategoryStat{Category: c, AvgBox: avg, Seen: a.seen, Total: a.total})
	}
	sort.Slice(d.WeakCategories, func(i, j int) bool {
		a, b := d.WeakCategories[i], d.WeakCategories[j]
		if a.AvgBox != b.AvgBox {
			return a.AvgBox < b.AvgBox
		}
		return a.Category < b.Category
	})
	if act, err := s.ActiveSession(ctx, user.ID); err == nil && act != nil {
		ref := SessionRef(*act)
		d.ActiveSession = &ref
	}
	return d, nil
}

// SearchDictionary does a case-insensitive substring search over command,
// summary, options and examples. An empty query returns everything.
func (s *Service) SearchDictionary(q, category string) []content.DictionaryEntry {
	q = strings.ToLower(strings.TrimSpace(q))
	var out []content.DictionaryEntry
	for _, e := range s.catalog.Get().Dictionary {
		if category != "" && e.Category != category {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(searchText(e)), q) {
			out = append(out, e)
		}
	}
	return out
}

func searchText(e content.DictionaryEntry) string {
	var b strings.Builder
	b.WriteString(e.ID + " " + e.Command + " " + e.Summary + " " + e.DangerNote)
	for _, o := range e.TopOptions {
		b.WriteString(" " + o.Flag + " " + o.Description)
	}
	for _, x := range e.Examples {
		b.WriteString(" " + x.Label + " " + x.Code)
	}
	return b.String()
}
