package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/session"
	"github.com/watawatan1984/linux-gym/src/domain/srs"
)

type querier interface {
	ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

// Store implements ports.Store.
type Store struct {
	db *sql.DB
	q  querier
	tx bool
}

// NewStore wraps an opened, migrated database.
func NewStore(db *sql.DB) *Store { return &Store{db: db, q: db} }

var _ ports.Store = (*Store)(nil)

// WithTx implements ports.Store. Nested calls reuse the outer transaction.
func (s *Store) WithTx(ctx context.Context, fn func(tx ports.Store) error) error {
	if s.tx {
		return fn(s)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(&Store{db: s.db, q: tx, tx: true}); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// Ping implements ports.Store.
func (s *Store) Ping(ctx context.Context) error {
	var one int
	return s.q.QueryRowContext(ctx, "SELECT 1").Scan(&one)
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ports.ErrNotFound
	}
	return err
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// ---- users ----

func (s *Store) CreateUser(ctx context.Context, u ports.NewUserRecord, now time.Time) (int64, error) {
	r, err := s.q.ExecContext(ctx, "INSERT INTO users(username,display_name,password_hash,role,must_change_password,created_at,updated_at) VALUES(?,?,?,?,?,?,?)",
		u.Username, u.DisplayName, u.PasswordHash, u.Role, b2i(u.MustChangePassword), ts(now), ts(now))
	if isUnique(err) {
		return 0, ports.ErrConflict
	}
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

const userCols = "id, username, display_name, role, must_change_password, password_hash, daily_goal_count, drill_level, disabled, created_at"

type rowScanner interface{ Scan(dest ...any) error }

func scanUserRow(row rowScanner) (ports.User, error) {
	var u ports.User
	var created string
	var disabled, mustChange int
	if err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &mustChange, &u.PasswordHash, &u.DailyGoalCount, &u.DrillLevel, &disabled, &created); err != nil {
		return u, err
	}
	u.Disabled = disabled != 0
	u.MustChangePassword = mustChange != 0
	u.CreatedAt = mustTS(created)
	return u, nil
}

func scanUser(row *sql.Row) (ports.User, error) {
	u, err := scanUserRow(row)
	return u, notFound(err)
}

func (s *Store) UserByUsername(ctx context.Context, username string) (ports.User, error) {
	return scanUser(s.q.QueryRowContext(ctx, "SELECT "+userCols+" FROM users WHERE username = ?", username))
}

func (s *Store) UserByID(ctx context.Context, id int64) (ports.User, error) {
	return scanUser(s.q.QueryRowContext(ctx, "SELECT "+userCols+" FROM users WHERE id = ?", id))
}

func (s *Store) ListUsers(ctx context.Context) ([]ports.User, error) {
	rows, err := s.q.QueryContext(ctx, "SELECT "+userCols+" FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ports.User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		u.PasswordHash = ""
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) SetPassword(ctx context.Context, id int64, hash string, mustChange bool, now time.Time) error {
	r, err := s.q.ExecContext(ctx, "UPDATE users SET password_hash=?, must_change_password=?, updated_at=? WHERE id=?", hash, b2i(mustChange), ts(now), id)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ports.ErrNotFound
	}
	return nil
}

func (s *Store) SetDrillLevel(ctx context.Context, id int64, level string, now time.Time) error {
	r, err := s.q.ExecContext(ctx, "UPDATE users SET drill_level=?, updated_at=? WHERE id=?", level, ts(now), id)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ports.ErrNotFound
	}
	return nil
}

func (s *Store) SetDisplayName(ctx context.Context, id int64, name string, now time.Time) error {
	r, err := s.q.ExecContext(ctx, "UPDATE users SET display_name=?, updated_at=? WHERE id=?", name, ts(now), id)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ports.ErrNotFound
	}
	return nil
}

func (s *Store) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := s.q.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE role='admin' AND disabled=0").Scan(&n)
	return n, err
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.q.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

// ---- auth sessions ----

func (s *Store) CreateAuthSession(ctx context.Context, a ports.AuthSession) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO auth_sessions(token_hash,user_id,csrf_token,created_at,last_seen_at,expires_at,ip,user_agent)
		VALUES(?,?,?,?,?,?,?,?)`, a.TokenHash, a.UserID, a.CSRFToken, ts(a.CreatedAt), ts(a.LastSeenAt), ts(a.ExpiresAt), a.IP, a.UserAgent)
	return err
}

func (s *Store) AuthSessionByHash(ctx context.Context, h string) (ports.AuthSession, error) {
	var a ports.AuthSession
	var c, l, e string
	err := s.q.QueryRowContext(ctx, `SELECT token_hash,user_id,csrf_token,created_at,last_seen_at,expires_at,ip,user_agent
		FROM auth_sessions WHERE token_hash=?`, h).Scan(&a.TokenHash, &a.UserID, &a.CSRFToken, &c, &l, &e, &a.IP, &a.UserAgent)
	if err != nil {
		return a, notFound(err)
	}
	a.CreatedAt, a.LastSeenAt, a.ExpiresAt = mustTS(c), mustTS(l), mustTS(e)
	return a, nil
}

func (s *Store) TouchAuthSession(ctx context.Context, h string, now, exp time.Time) error {
	_, err := s.q.ExecContext(ctx, "UPDATE auth_sessions SET last_seen_at=?, expires_at=? WHERE token_hash=?", ts(now), ts(exp), h)
	return err
}

func (s *Store) DeleteAuthSession(ctx context.Context, h string) error {
	_, err := s.q.ExecContext(ctx, "DELETE FROM auth_sessions WHERE token_hash=?", h)
	return err
}

func (s *Store) DeleteAuthSessionsForUser(ctx context.Context, uid int64) error {
	_, err := s.q.ExecContext(ctx, "DELETE FROM auth_sessions WHERE user_id=?", uid)
	return err
}

func (s *Store) DeleteExpiredAuthSessions(ctx context.Context, now time.Time) (int64, error) {
	r, err := s.q.ExecContext(ctx, "DELETE FROM auth_sessions WHERE expires_at <= ?", ts(now))
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

// ---- login failures ----

func (s *Store) AddLoginFailure(ctx context.Context, key string, at time.Time) error {
	_, err := s.q.ExecContext(ctx, "INSERT INTO login_failures(key,at) VALUES(?,?)", key, ts(at))
	return err
}

func (s *Store) CountLoginFailures(ctx context.Context, key string, since time.Time) (int, error) {
	var n int
	err := s.q.QueryRowContext(ctx, "SELECT COUNT(*) FROM login_failures WHERE key=? AND at >= ?", key, ts(since)).Scan(&n)
	return n, err
}

func (s *Store) ClearLoginFailures(ctx context.Context, key string) error {
	_, err := s.q.ExecContext(ctx, "DELETE FROM login_failures WHERE key=?", key)
	return err
}

func (s *Store) PruneLoginFailures(ctx context.Context, before time.Time) error {
	_, err := s.q.ExecContext(ctx, "DELETE FROM login_failures WHERE at < ?", ts(before))
	return err
}

// ---- content ----

// SyncContent upserts catalog rows and marks rows missing from the catalog
// as retired (history referencing them stays valid).
func (s *Store) SyncContent(ctx context.Context, rows []ports.ContentRow, now time.Time) (int, error) {
	changed := 0
	err := s.WithTx(ctx, func(txs ports.Store) error {
		tx := txs.(*Store)
		existing := map[string]string{}
		r, err := tx.q.QueryContext(ctx, "SELECT id, content_hash || '|' || COALESCE(retired_at,'') FROM content_items")
		if err != nil {
			return err
		}
		for r.Next() {
			var id, h string
			if err := r.Scan(&id, &h); err != nil {
				r.Close()
				return err
			}
			existing[id] = h
		}
		r.Close()
		if err := r.Err(); err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, c := range rows {
			seen[c.ID] = true
			if existing[c.ID] == c.Hash+"|" {
				continue
			}
			changed++
			if _, err := tx.q.ExecContext(ctx, `INSERT INTO content_items(id,mode,category,title,difficulty,status,file_path,content_hash,synced_at,retired_at)
				VALUES(?,?,?,?,?,?,?,?,?,NULL)
				ON CONFLICT(id) DO UPDATE SET mode=excluded.mode, category=excluded.category, title=excluded.title,
				  difficulty=excluded.difficulty, status=excluded.status, file_path=excluded.file_path,
				  content_hash=excluded.content_hash, synced_at=excluded.synced_at, retired_at=NULL`,
				c.ID, c.Mode, c.Category, c.Title, c.Difficulty, c.Status, c.FilePath, c.Hash, ts(now)); err != nil {
				return err
			}
		}
		for id, h := range existing {
			if !seen[id] && strings.HasSuffix(h, "|") { // not seen and not yet retired
				changed++
				if _, err := tx.q.ExecContext(ctx, "UPDATE content_items SET retired_at=? WHERE id=?", ts(now), id); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return changed, err
}

// ---- lab sessions ----

const labCols = "id,user_id,mode,runtime_type,instance_name,status,current_content_id,allocated_loops_json,created_at,last_active_at,ended_at,end_reason"

func (s *Store) InsertLabSession(ctx context.Context, l session.Session) error {
	loops, _ := json.Marshal(nonNil(l.AllocatedLoops))
	_, err := s.q.ExecContext(ctx, "INSERT INTO lab_sessions("+labCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
		l.ID, l.UserID, string(l.Mode), l.RuntimeType, l.InstanceName, string(l.Status), l.CurrentContentID, string(loops),
		ts(l.CreatedAt), ts(l.LastActiveAt), nullTS(l.EndedAt), string(l.EndReason))
	return err
}

func (s *Store) UpdateLabSession(ctx context.Context, l session.Session) error {
	loops, _ := json.Marshal(nonNil(l.AllocatedLoops))
	r, err := s.q.ExecContext(ctx, `UPDATE lab_sessions SET status=?, current_content_id=?, allocated_loops_json=?, last_active_at=?, ended_at=?, end_reason=? WHERE id=?`,
		string(l.Status), l.CurrentContentID, string(loops), ts(l.LastActiveAt), nullTS(l.EndedAt), string(l.EndReason), l.ID)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ports.ErrNotFound
	}
	return nil
}

func nonNil(v []int) []int {
	if v == nil {
		return []int{}
	}
	return v
}

func scanLab(sc interface{ Scan(...any) error }) (session.Session, error) {
	var l session.Session
	var mode, status, loops, created, last, reason string
	var ended sql.NullString
	if err := sc.Scan(&l.ID, &l.UserID, &mode, &l.RuntimeType, &l.InstanceName, &status, &l.CurrentContentID, &loops, &created, &last, &ended, &reason); err != nil {
		return l, notFound(err)
	}
	l.Mode, l.Status, l.EndReason = session.Mode(mode), session.Status(status), session.EndReason(reason)
	if err := json.Unmarshal([]byte(loops), &l.AllocatedLoops); err != nil {
		return l, fmt.Errorf("lab session %s: bad loops json: %w", l.ID, err)
	}
	l.CreatedAt, l.LastActiveAt, l.EndedAt = mustTS(created), mustTS(last), ptrTS(ended)
	return l, nil
}

func (s *Store) LabSession(ctx context.Context, id string) (session.Session, error) {
	return scanLab(s.q.QueryRowContext(ctx, "SELECT "+labCols+" FROM lab_sessions WHERE id=?", id))
}

func (s *Store) ActiveLabSessions(ctx context.Context) ([]session.Session, error) {
	rows, err := s.q.QueryContext(ctx, "SELECT "+labCols+" FROM lab_sessions WHERE status <> 'terminated' ORDER BY created_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []session.Session
	for rows.Next() {
		l, err := scanLab(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) TouchLabSession(ctx context.Context, id string, at time.Time) error {
	_, err := s.q.ExecContext(ctx, "UPDATE lab_sessions SET last_active_at=? WHERE id=? AND last_active_at < ?", ts(at), id, ts(at))
	return err
}

// ---- drill items ----

func (s *Store) InsertDrillItems(ctx context.Context, items []ports.DrillItem) error {
	for _, it := range items {
		if _, err := s.q.ExecContext(ctx, `INSERT INTO drill_set_items(session_id,position,content_id,started_at,hints_shown,attempts,result,finished_at)
			VALUES(?,?,?,?,?,?,?,?)`, it.SessionID, it.Position, it.ContentID, nullTS(it.StartedAt), it.HintsShown, it.Attempts, it.Result, nullTS(it.FinishedAt)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DrillItems(ctx context.Context, sid string) ([]ports.DrillItem, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT session_id,position,content_id,started_at,hints_shown,attempts,result,finished_at
		FROM drill_set_items WHERE session_id=? ORDER BY position`, sid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ports.DrillItem
	for rows.Next() {
		var it ports.DrillItem
		var st, fin sql.NullString
		if err := rows.Scan(&it.SessionID, &it.Position, &it.ContentID, &st, &it.HintsShown, &it.Attempts, &it.Result, &fin); err != nil {
			return nil, err
		}
		it.StartedAt, it.FinishedAt = ptrTS(st), ptrTS(fin)
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) UpdateDrillItem(ctx context.Context, it ports.DrillItem) error {
	r, err := s.q.ExecContext(ctx, `UPDATE drill_set_items SET started_at=?, hints_shown=?, attempts=?, result=?, finished_at=? WHERE session_id=? AND position=?`,
		nullTS(it.StartedAt), it.HintsShown, it.Attempts, it.Result, nullTS(it.FinishedAt), it.SessionID, it.Position)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ports.ErrNotFound
	}
	return nil
}

// ---- progress ----

func (s *Store) Progress(ctx context.Context, uid int64) (map[string]srs.Progress, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT content_id,box_level,pass_count,fail_count,best_time_sec,next_review_at,last_attempted_at
		FROM drill_progresses WHERE user_id=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]srs.Progress{}
	for rows.Next() {
		var p srs.Progress
		var next, last string
		if err := rows.Scan(&p.ContentID, &p.Box, &p.PassCount, &p.FailCount, &p.BestTimeSec, &next, &last); err != nil {
			return nil, err
		}
		p.NextReviewAt, p.LastAttemptedAt = mustTS(next), mustTS(last)
		out[p.ContentID] = p
	}
	return out, rows.Err()
}

func (s *Store) UpsertProgress(ctx context.Context, uid int64, p srs.Progress) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO drill_progresses(user_id,content_id,box_level,pass_count,fail_count,best_time_sec,next_review_at,last_attempted_at)
		VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(user_id,content_id) DO UPDATE SET box_level=excluded.box_level, pass_count=excluded.pass_count,
		fail_count=excluded.fail_count, best_time_sec=excluded.best_time_sec, next_review_at=excluded.next_review_at, last_attempted_at=excluded.last_attempted_at`,
		uid, p.ContentID, p.Box, p.PassCount, p.FailCount, p.BestTimeSec, ts(p.NextReviewAt), ts(p.LastAttemptedAt))
	return err
}

func (s *Store) ReflexProgress(ctx context.Context, uid int64) (map[string]srs.ReflexProgress, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT card_id,box_level,streak,pass_count,fail_count,best_ms,last_ms,answer_shown,next_review_at,last_attempted_at
		FROM reflex_progresses WHERE user_id=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]srs.ReflexProgress{}
	for rows.Next() {
		var p srs.ReflexProgress
		var shown int
		var next, last string
		if err := rows.Scan(&p.CardID, &p.Box, &p.Streak, &p.PassCount, &p.FailCount, &p.BestMs, &p.LastMs, &shown, &next, &last); err != nil {
			return nil, err
		}
		p.AnswerShown = shown != 0
		p.NextReviewAt, p.LastAttemptedAt = mustTS(next), mustTS(last)
		out[p.CardID] = p
	}
	return out, rows.Err()
}

func (s *Store) UpsertReflexProgress(ctx context.Context, uid int64, p srs.ReflexProgress) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO reflex_progresses(user_id,card_id,box_level,streak,pass_count,fail_count,best_ms,last_ms,answer_shown,next_review_at,last_attempted_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(user_id,card_id) DO UPDATE SET box_level=excluded.box_level, streak=excluded.streak,
		pass_count=excluded.pass_count, fail_count=excluded.fail_count, best_ms=excluded.best_ms, last_ms=excluded.last_ms,
		answer_shown=excluded.answer_shown, next_review_at=excluded.next_review_at, last_attempted_at=excluded.last_attempted_at`,
		uid, p.CardID, p.Box, p.Streak, p.PassCount, p.FailCount, p.BestMs, p.LastMs, b2i(p.AnswerShown), ts(p.NextReviewAt), ts(p.LastAttemptedAt))
	return err
}

// ---- scenarios ----

func (s *Store) InsertScenarioRun(ctx context.Context, r ports.ScenarioRun) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO scenario_runs(session_id,content_id,started_at,max_hint_level,verified_at,quiz_answered_at,quiz_passed,mode,guide_step,guide_generation)
		VALUES(?,?,?,?,?,?,?,COALESCE(NULLIF(?,''),'normal'),?,?)`,
		r.SessionID, r.ContentID, ts(r.StartedAt), r.MaxHintLevel, nullTS(r.VerifiedAt), nullTS(r.QuizAnsweredAt), b2i(r.QuizPassed), r.Mode, r.GuideStep, r.GuideGeneration)
	return err
}

func (s *Store) ScenarioRun(ctx context.Context, sid string) (ports.ScenarioRun, error) {
	var r ports.ScenarioRun
	var st string
	var v, q sql.NullString
	var qp int
	err := s.q.QueryRowContext(ctx, `SELECT session_id,content_id,started_at,max_hint_level,verified_at,quiz_answered_at,quiz_passed,mode,guide_step,guide_generation FROM scenario_runs WHERE session_id=?`, sid).
		Scan(&r.SessionID, &r.ContentID, &st, &r.MaxHintLevel, &v, &q, &qp, &r.Mode, &r.GuideStep, &r.GuideGeneration)
	if err != nil {
		return r, notFound(err)
	}
	r.StartedAt, r.VerifiedAt, r.QuizAnsweredAt, r.QuizPassed = mustTS(st), ptrTS(v), ptrTS(q), qp != 0
	return r, nil
}

func (s *Store) UpdateScenarioRun(ctx context.Context, r ports.ScenarioRun) error {
	_, err := s.q.ExecContext(ctx, `UPDATE scenario_runs SET max_hint_level=?, verified_at=?, quiz_answered_at=?, quiz_passed=?, guide_step=?, guide_generation=? WHERE session_id=?`,
		r.MaxHintLevel, nullTS(r.VerifiedAt), nullTS(r.QuizAnsweredAt), b2i(r.QuizPassed), r.GuideStep, r.GuideGeneration, r.SessionID)
	return err
}

func (s *Store) ScenarioCompletions(ctx context.Context, uid int64) (map[string]ports.ScenarioCompletion, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT content_id,status,max_hint_level_used,quiz_passed,best_clear_sec,clear_count,first_cleared_at,last_cleared_at
		FROM scenario_completions WHERE user_id=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]ports.ScenarioCompletion{}
	for rows.Next() {
		c := ports.ScenarioCompletion{UserID: uid}
		var qp int
		var f, l sql.NullString
		if err := rows.Scan(&c.ContentID, &c.Status, &c.MaxHintLevelUsed, &qp, &c.BestClearSec, &c.ClearCount, &f, &l); err != nil {
			return nil, err
		}
		c.QuizPassed, c.FirstClearedAt, c.LastClearedAt = qp != 0, ptrTS(f), ptrTS(l)
		out[c.ContentID] = c
	}
	return out, rows.Err()
}

func (s *Store) UpsertScenarioCompletion(ctx context.Context, c ports.ScenarioCompletion) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO scenario_completions(user_id,content_id,status,max_hint_level_used,quiz_passed,best_clear_sec,clear_count,first_cleared_at,last_cleared_at)
		VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(user_id,content_id) DO UPDATE SET status=excluded.status, max_hint_level_used=excluded.max_hint_level_used,
		quiz_passed=excluded.quiz_passed, best_clear_sec=excluded.best_clear_sec, clear_count=excluded.clear_count,
		first_cleared_at=excluded.first_cleared_at, last_cleared_at=excluded.last_cleared_at`,
		c.UserID, c.ContentID, c.Status, c.MaxHintLevelUsed, b2i(c.QuizPassed), c.BestClearSec, c.ClearCount, nullTS(c.FirstClearedAt), nullTS(c.LastClearedAt))
	return err
}

// ---- attempts & stats ----

func (s *Store) InsertAttempt(ctx context.Context, a ports.Attempt) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO attempt_logs(user_id,session_id,content_id,mode,passed,elapsed_sec,hint_level_used,verify_output,created_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, a.UserID, a.SessionID, a.ContentID, a.Mode, b2i(a.Passed), a.ElapsedSec, a.HintLevelUsed, a.VerifyOutput, ts(a.CreatedAt))
	return err
}

func (s *Store) AddDailyStat(ctx context.Context, uid int64, date string, drills, scenarios, sec int) error {
	_, err := s.q.ExecContext(ctx, `INSERT INTO daily_stats(user_id,target_date,drills_solved_count,scenarios_cleared_count,active_study_sec) VALUES(?,?,?,?,?)
		ON CONFLICT(user_id,target_date) DO UPDATE SET drills_solved_count=drills_solved_count+excluded.drills_solved_count,
		scenarios_cleared_count=scenarios_cleared_count+excluded.scenarios_cleared_count, active_study_sec=active_study_sec+excluded.active_study_sec`,
		uid, date, drills, scenarios, sec)
	return err
}

func (s *Store) DailyStats(ctx context.Context, uid int64, from, to string) ([]ports.DailyStat, error) {
	rows, err := s.q.QueryContext(ctx, `SELECT target_date,drills_solved_count,scenarios_cleared_count,active_study_sec FROM daily_stats
		WHERE user_id=? AND target_date BETWEEN ? AND ? ORDER BY target_date`, uid, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ports.DailyStat
	for rows.Next() {
		var d ports.DailyStat
		if err := rows.Scan(&d.Date, &d.DrillsSolvedCount, &d.ScenariosClearedCount, &d.ActiveStudySec); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ---- audit ----

func (s *Store) AppendAudit(ctx context.Context, e ports.AuditEvent) error {
	detail := "{}"
	if len(e.Detail) > 0 {
		b, err := json.Marshal(e.Detail)
		if err != nil {
			return err
		}
		detail = string(b)
	}
	_, err := s.q.ExecContext(ctx, `INSERT INTO audit_events(at,actor_user_id,action,target,outcome,ip,detail_json) VALUES(?,?,?,?,?,?,?)`,
		ts(e.At), e.ActorUserID, e.Action, e.Target, e.Outcome, e.IP, detail)
	return err
}

func (s *Store) PruneAudit(ctx context.Context, before time.Time) (int64, error) {
	r, err := s.q.ExecContext(ctx, "DELETE FROM audit_events WHERE at < ?", ts(before))
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

// ---- loop pool ----

// ErrPoolExhausted means not enough free loop devices.
var ErrPoolExhausted = errors.New("loop device pool exhausted")

// ErrNASBusy means another session already holds loop devices. md array
// names (/dev/md0 ...) live in the host kernel, not in the container, so two
// NAS labs at once would see each other's arrays; they are serialised.
var ErrNASBusy = errors.New("another NAS lab is running on this host (md devices are host-global); try again when it ends")

func (s *Store) AllocateLoops(ctx context.Context, sid string, candidates []int, n int, now time.Time) ([]int, error) {
	var got []int
	err := s.WithTx(ctx, func(txs ports.Store) error {
		tx := txs.(*Store)
		taken, err := tx.AllocatedLoops(ctx)
		if err != nil {
			return err
		}
		for _, owner := range taken {
			if owner != sid {
				return ErrNASBusy
			}
		}
		for _, c := range candidates {
			if len(got) == n {
				break
			}
			if _, busy := taken[c]; busy {
				continue
			}
			if _, err := tx.q.ExecContext(ctx, "INSERT INTO loop_allocations(loop_index,session_id,allocated_at) VALUES(?,?,?)", c, sid, ts(now)); err != nil {
				return err
			}
			got = append(got, c)
		}
		if len(got) < n {
			return ErrPoolExhausted
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return got, nil
}

func (s *Store) ReleaseLoops(ctx context.Context, sid string) ([]int, error) {
	var out []int
	err := s.WithTx(ctx, func(txs ports.Store) error {
		tx := txs.(*Store)
		rows, err := tx.q.QueryContext(ctx, "SELECT loop_index FROM loop_allocations WHERE session_id=? ORDER BY loop_index", sid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var i int
			if err := rows.Scan(&i); err != nil {
				rows.Close()
				return err
			}
			out = append(out, i)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		_, err = tx.q.ExecContext(ctx, "DELETE FROM loop_allocations WHERE session_id=?", sid)
		return err
	})
	return out, err
}

func (s *Store) AllocatedLoops(ctx context.Context) (map[int]string, error) {
	rows, err := s.q.QueryContext(ctx, "SELECT loop_index, session_id FROM loop_allocations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]string{}
	for rows.Next() {
		var i int
		var sid string
		if err := rows.Scan(&i, &sid); err != nil {
			return nil, err
		}
		out[i] = sid
	}
	return out, rows.Err()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
