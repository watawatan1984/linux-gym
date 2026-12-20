// Package sqlite implements ports.Store on SQLite (pure-Go driver, no CGO),
// with embedded forward-only migrations whose checksums are verified at
// every start.
package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite" // database/sql driver "sqlite"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// timeFormat is fixed-width UTC so string comparison equals time order.
const timeFormat = "2006-01-02T15:04:05.000000Z"

func ts(t time.Time) string { return t.UTC().Format(timeFormat) }

func parseTS(s string) (time.Time, error) { return time.Parse(timeFormat, s) }

func mustTS(s string) time.Time {
	t, err := parseTS(s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func nullTS(t *time.Time) any {
	if t == nil {
		return nil
	}
	return ts(*t)
}

func ptrTS(ns sql.NullString) *time.Time {
	if !ns.Valid {
		return nil
	}
	t := mustTS(ns.String)
	return &t
}

// Open opens (creating if needed) the database at path with WAL, foreign
// keys and a busy timeout. A single connection serialises writes, which is
// the correct model for SQLite and removes SQLITE_BUSY races.
func Open(path string) (*sql.DB, error) {
	q := url.Values{}
	for _, p := range []string{"journal_mode(WAL)", "busy_timeout(5000)", "foreign_keys(1)", "synchronous(NORMAL)", "temp_store(MEMORY)"} {
		q.Add("_pragma", p)
	}
	q.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxIdleTime(0)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil {
		db.Close()
		return nil, err
	}
	if !strings.EqualFold(mode, "wal") && path != ":memory:" {
		db.Close()
		return nil, fmt.Errorf("sqlite journal_mode is %q, want wal", mode)
	}
	return db, nil
}

type migration struct {
	version  int
	name     string
	sql      string
	checksum string
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, err
	}
	var out []migration
	seen := map[int]bool{}
	for _, e := range entries {
		name := e.Name()
		v, err := strconv.Atoi(strings.SplitN(name, "_", 2)[0])
		if err != nil || v <= 0 {
			return nil, fmt.Errorf("bad migration file name %q", name)
		}
		if seen[v] {
			return nil, fmt.Errorf("duplicate migration version %d", v)
		}
		seen[v] = true
		b, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		out = append(out, migration{version: v, name: name, sql: string(b), checksum: hex.EncodeToString(sum[:])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].version < out[j].version })
	for i, m := range out {
		if m.version != i+1 {
			return nil, fmt.Errorf("migration versions must be contiguous from 1; %s breaks the sequence", m.name)
		}
	}
	return out, nil
}

// ErrMigrationTampered means an applied migration file was modified.
var ErrMigrationTampered = errors.New("applied migration was modified")

// Migrate applies pending migrations in order, each in its own transaction,
// and refuses to run if an applied migration's checksum changed or if the
// database is newer than this binary (downgrade protection).
func Migrate(ctx context.Context, db *sql.DB) (applied []string, err error) {
	ms, err := loadMigrations()
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY, name TEXT NOT NULL, checksum TEXT NOT NULL, applied_at TEXT NOT NULL) STRICT`); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, "SELECT version, name, checksum FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	done := map[int]string{}
	for rows.Next() {
		var v int
		var n, c string
		if err := rows.Scan(&v, &n, &c); err != nil {
			rows.Close()
			return nil, err
		}
		done[v] = c
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for v := range done {
		if v > len(ms) {
			return nil, fmt.Errorf("database schema version %d is newer than this binary (max %d); refusing to start", v, len(ms))
		}
	}
	for _, m := range ms {
		if sum, ok := done[m.version]; ok {
			if sum != m.checksum {
				return nil, fmt.Errorf("%w: %s", ErrMigrationTampered, m.name)
			}
			continue
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return applied, err
		}
		if _, err := tx.ExecContext(ctx, m.sql); err != nil {
			tx.Rollback()
			return applied, fmt.Errorf("migration %s: %w", m.name, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,name,checksum,applied_at) VALUES(?,?,?,?)",
			m.version, m.name, m.checksum, ts(time.Now())); err != nil {
			tx.Rollback()
			return applied, err
		}
		if err := tx.Commit(); err != nil {
			return applied, err
		}
		applied = append(applied, m.name)
	}
	return applied, nil
}

// Backup writes a consistent copy of the database to dst using VACUUM INTO.
// dst must not exist.
func Backup(ctx context.Context, db *sql.DB, dst string) error {
	_, err := db.ExecContext(ctx, "VACUUM INTO ?", dst)
	return err
}

// IntegrityCheck runs PRAGMA integrity_check.
func IntegrityCheck(ctx context.Context, db *sql.DB) error {
	var res string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&res); err != nil {
		return err
	}
	if res != "ok" {
		return fmt.Errorf("integrity_check: %s", res)
	}
	return nil
}
