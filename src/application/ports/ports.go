// Package ports declares the persistence interfaces the application layer
// depends on. The SQLite implementation lives in infrastructure/sqlite.
package ports

import (
	"context"
	"errors"
	"time"

	"github.com/watawatan1984/linux-gym/src/domain/session"
	"github.com/watawatan1984/linux-gym/src/domain/srs"
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

// ErrConflict is returned on a uniqueness violation.
var ErrConflict = errors.New("conflict")

// Roles. Only an admin may manage accounts.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User is an account.
type User struct {
	ID                 int64
	Username           string
	DisplayName        string // "" means "show the username"
	Role               string
	MustChangePassword bool
	PasswordHash       string
	DailyGoalCount     int
	DrillLevel         string // chosen 千本ノック class (content.Level)
	Disabled           bool
	CreatedAt          time.Time
}

// NewUserRecord is what the store needs to insert an account.
type NewUserRecord struct {
	Username           string
	DisplayName        string
	PasswordHash       string
	Role               string
	MustChangePassword bool
}

// AuthSession is a login session (token stored hashed).
type AuthSession struct {
	TokenHash  string
	UserID     int64
	CSRFToken  string
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
	IP         string
	UserAgent  string
}

// ContentRow is the DB mirror of a catalog item.
type ContentRow struct {
	ID, Mode, Category, Title, Status, FilePath, Hash string
	Difficulty                                        int
}

// DrillItem is one position of a drill set.
type DrillItem struct {
	SessionID  string
	Position   int
	ContentID  string
	StartedAt  *time.Time
	HintsShown int
	Attempts   int
	Result     string // "", "passed", "skipped"
	FinishedAt *time.Time
}

// ScenarioRun is per-session scenario state.
type ScenarioRun struct {
	SessionID       string
	ContentID       string
	Mode            string
	GuideStep       int
	GuideGeneration int
	StartedAt       time.Time
	MaxHintLevel    int
	VerifiedAt      *time.Time
	QuizAnsweredAt  *time.Time
	QuizPassed      bool
}

// ScenarioCompletion is the per-user aggregate for a scenario.
type ScenarioCompletion struct {
	UserID           int64
	ContentID        string
	Status           string
	MaxHintLevelUsed int
	QuizPassed       bool
	BestClearSec     int
	ClearCount       int
	FirstClearedAt   *time.Time
	LastClearedAt    *time.Time
}

// Attempt is one graded attempt.
type Attempt struct {
	UserID        int64
	SessionID     string
	ContentID     string
	Mode          string
	Passed        bool
	ElapsedSec    int
	HintLevelUsed int
	VerifyOutput  string
	CreatedAt     time.Time
}

// DailyStat is a per-day aggregate.
type DailyStat struct {
	Date                  string
	DrillsSolvedCount     int
	ScenariosClearedCount int
	ActiveStudySec        int
}

// AuditEvent is an append-only audit record.
type AuditEvent struct {
	At          time.Time
	ActorUserID *int64
	Action      string
	Target      string
	Outcome     string // success | failure | denied
	IP          string
	Detail      map[string]any
}

// Store is the full persistence port. Implementations must be safe for
// concurrent use. WithTx runs fn inside one write transaction; the Store
// passed to fn must be used for every call inside it.
type Store interface {
	WithTx(ctx context.Context, fn func(tx Store) error) error
	Ping(ctx context.Context) error

	CreateUser(ctx context.Context, u NewUserRecord, now time.Time) (int64, error)
	UserByUsername(ctx context.Context, username string) (User, error)
	UserByID(ctx context.Context, id int64) (User, error)
	// ListUsers returns every account without password hashes.
	ListUsers(ctx context.Context) ([]User, error)
	SetPassword(ctx context.Context, id int64, hash string, mustChange bool, now time.Time) error
	SetDisplayName(ctx context.Context, id int64, name string, now time.Time) error
	SetDrillLevel(ctx context.Context, id int64, level string, now time.Time) error
	CountUsers(ctx context.Context) (int, error)
	CountAdmins(ctx context.Context) (int, error)

	CreateAuthSession(ctx context.Context, s AuthSession) error
	AuthSessionByHash(ctx context.Context, tokenHash string) (AuthSession, error)
	TouchAuthSession(ctx context.Context, tokenHash string, now, expires time.Time) error
	DeleteAuthSession(ctx context.Context, tokenHash string) error
	DeleteAuthSessionsForUser(ctx context.Context, userID int64) error
	DeleteExpiredAuthSessions(ctx context.Context, now time.Time) (int64, error)

	AddLoginFailure(ctx context.Context, key string, at time.Time) error
	CountLoginFailures(ctx context.Context, key string, since time.Time) (int, error)
	ClearLoginFailures(ctx context.Context, key string) error
	PruneLoginFailures(ctx context.Context, before time.Time) error

	SyncContent(ctx context.Context, rows []ContentRow, now time.Time) (changed int, err error)

	InsertLabSession(ctx context.Context, s session.Session) error
	UpdateLabSession(ctx context.Context, s session.Session) error
	LabSession(ctx context.Context, id string) (session.Session, error)
	ActiveLabSessions(ctx context.Context) ([]session.Session, error)
	TouchLabSession(ctx context.Context, id string, at time.Time) error

	InsertDrillItems(ctx context.Context, items []DrillItem) error
	DrillItems(ctx context.Context, sessionID string) ([]DrillItem, error)
	UpdateDrillItem(ctx context.Context, it DrillItem) error

	Progress(ctx context.Context, userID int64) (map[string]srs.Progress, error)
	UpsertProgress(ctx context.Context, userID int64, p srs.Progress) error

	ReflexProgress(ctx context.Context, userID int64) (map[string]srs.ReflexProgress, error)
	UpsertReflexProgress(ctx context.Context, userID int64, p srs.ReflexProgress) error

	InsertScenarioRun(ctx context.Context, r ScenarioRun) error
	ScenarioRun(ctx context.Context, sessionID string) (ScenarioRun, error)
	UpdateScenarioRun(ctx context.Context, r ScenarioRun) error
	ScenarioCompletions(ctx context.Context, userID int64) (map[string]ScenarioCompletion, error)
	UpsertScenarioCompletion(ctx context.Context, c ScenarioCompletion) error

	InsertAttempt(ctx context.Context, a Attempt) error
	AddDailyStat(ctx context.Context, userID int64, date string, drills, scenarios, studySec int) error
	DailyStats(ctx context.Context, userID int64, fromDate, toDate string) ([]DailyStat, error)

	AppendAudit(ctx context.Context, e AuditEvent) error
	PruneAudit(ctx context.Context, before time.Time) (int64, error)

	AllocateLoops(ctx context.Context, sessionID string, candidates []int, n int, now time.Time) ([]int, error)
	ReleaseLoops(ctx context.Context, sessionID string) ([]int, error)
	AllocatedLoops(ctx context.Context) (map[int]string, error)
}
