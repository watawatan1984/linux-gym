package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/watawatan1984/linux-gym/src/application/ports"
)

// bcryptCost is the work factor (~250ms on an Ampere A1 core).
const bcryptCost = 12

// Password policy: length beats complexity rules (NIST SP 800-63B).
const (
	MinPasswordLen = 12
	MaxPasswordLen = 72 // bcrypt input limit in bytes
)

func mustDummyHash() string {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcryptCost)
	if err != nil {
		panic(err)
	}
	return string(h)
}

// ValidatePassword enforces the password policy.
func ValidatePassword(pw string) error {
	if utf8.RuneCountInString(pw) < MinPasswordLen {
		return fmt.Errorf("%w: password must be at least %d characters", ErrBadRequest, MinPasswordLen)
	}
	if len(pw) > MaxPasswordLen {
		return fmt.Errorf("%w: password must be at most %d bytes", ErrBadRequest, MaxPasswordLen)
	}
	return nil
}

// ValidUsername reports whether a username is acceptable.
func ValidUsername(u string) bool {
	if len(u) < 3 || len(u) > 32 {
		return false
	}
	for _, r := range u {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return true
}

// CreateUser creates an account (CLI only; there is no web sign-up).
func (s *Service) CreateUser(ctx context.Context, username, password string) (int64, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !ValidUsername(username) {
		return 0, fmt.Errorf("%w: username must be 3-32 chars of a-z 0-9 . _ -", ErrBadRequest)
	}
	if err := ValidatePassword(password); err != nil {
		return 0, err
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return 0, err
	}
	id, err := s.store.CreateUser(ctx, username, string(h), s.clock.Now())
	if errors.Is(err, ports.ErrConflict) {
		return 0, fmt.Errorf("%w: user %q already exists", ErrBadRequest, username)
	}
	if err == nil {
		s.audit(ctx, &id, "user.create", username, "success", "cli", nil)
	}
	return id, err
}

// SetPassword changes a password and revokes every login session.
func (s *Service) SetPassword(ctx context.Context, username, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	u, err := s.store.UserByUsername(ctx, strings.ToLower(username))
	if err != nil {
		return fmt.Errorf("%w: user %q", ErrNotFound, username)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return err
	}
	err = s.store.WithTx(ctx, func(tx ports.Store) error {
		if err := tx.SetPassword(ctx, u.ID, string(h), s.clock.Now()); err != nil {
			return err
		}
		return tx.DeleteAuthSessionsForUser(ctx, u.ID)
	})
	if err == nil {
		s.audit(ctx, &u.ID, "user.password_reset", u.Username, "success", "cli", nil)
	}
	return err
}

// Login is a successful authentication result.
type Login struct {
	Token     string // raw token for the cookie; never stored
	CSRFToken string
	User      ports.User
	ExpiresAt time.Time
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken returns the storage key of a session token.
func HashToken(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

// Login checks credentials with brute-force protection keyed by both the
// username and the client IP, and constant-ish timing for unknown users.
func (s *Service) Login(ctx context.Context, username, password, ip, ua string) (Login, error) {
	now := s.clock.Now()
	username = strings.ToLower(strings.TrimSpace(username))
	if len(username) > 64 || len(password) > 1024 {
		return Login{}, ErrUnauthorized
	}
	since := now.Add(-s.limits.LoginFailWindow)
	keys := []string{"u:" + username, "ip:" + ip}
	for _, k := range keys {
		n, err := s.store.CountLoginFailures(ctx, k, since)
		if err != nil {
			return Login{}, err
		}
		if n >= s.limits.LoginMaxFails {
			s.audit(ctx, nil, "auth.login", username, "denied", ip, map[string]any{"reason": "rate_limited"})
			s.metrics.Inc("linuxgym_login_total", "outcome", "rate_limited")
			return Login{}, ErrRateLimited
		}
	}
	u, err := s.store.UserByUsername(ctx, username)
	hash := s.dummyPwd
	if err == nil {
		hash = u.PasswordHash
	} else if !errors.Is(err, ports.ErrNotFound) {
		return Login{}, err
	}
	cmpErr := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil || cmpErr != nil || u.Disabled {
		for _, k := range keys {
			if ferr := s.store.AddLoginFailure(ctx, k, now); ferr != nil {
				return Login{}, ferr
			}
		}
		s.audit(ctx, nil, "auth.login", username, "failure", ip, nil)
		s.metrics.Inc("linuxgym_login_total", "outcome", "failure")
		return Login{}, ErrUnauthorized
	}
	tok, err := randomToken(32)
	if err != nil {
		return Login{}, err
	}
	csrf, err := randomToken(32)
	if err != nil {
		return Login{}, err
	}
	exp := now.Add(s.limits.AuthIdleTTL)
	if err := s.store.WithTx(ctx, func(tx ports.Store) error {
		if err := tx.CreateAuthSession(ctx, ports.AuthSession{TokenHash: HashToken(tok), UserID: u.ID, CSRFToken: csrf,
			CreatedAt: now, LastSeenAt: now, ExpiresAt: exp, IP: ip, UserAgent: truncate(ua, 256)}); err != nil {
			return err
		}
		return tx.ClearLoginFailures(ctx, "u:"+username)
	}); err != nil {
		return Login{}, err
	}
	s.audit(ctx, &u.ID, "auth.login", username, "success", ip, nil)
	s.metrics.Inc("linuxgym_login_total", "outcome", "success")
	return Login{Token: tok, CSRFToken: csrf, User: u, ExpiresAt: exp}, nil
}

// Principal is an authenticated request identity.
type Principal struct {
	User      ports.User
	TokenHash string
	CSRFToken string
}

// Authenticate resolves a session token, enforcing idle and absolute
// expiry, and slides the idle window (at most once a minute).
func (s *Service) Authenticate(ctx context.Context, tok string) (Principal, error) {
	if tok == "" || len(tok) > 128 {
		return Principal{}, ErrUnauthorized
	}
	now := s.clock.Now()
	h := HashToken(tok)
	a, err := s.store.AuthSessionByHash(ctx, h)
	if err != nil {
		return Principal{}, ErrUnauthorized
	}
	if !now.Before(a.ExpiresAt) || now.Sub(a.CreatedAt) > s.limits.AuthAbsoluteTTL {
		_ = s.store.DeleteAuthSession(ctx, h)
		return Principal{}, ErrUnauthorized
	}
	u, err := s.store.UserByID(ctx, a.UserID)
	if err != nil || u.Disabled {
		return Principal{}, ErrUnauthorized
	}
	if now.Sub(a.LastSeenAt) > time.Minute {
		exp := now.Add(s.limits.AuthIdleTTL)
		if abs := a.CreatedAt.Add(s.limits.AuthAbsoluteTTL); exp.After(abs) {
			exp = abs
		}
		_ = s.store.TouchAuthSession(ctx, h, now, exp)
	}
	return Principal{User: u, TokenHash: h, CSRFToken: a.CSRFToken}, nil
}

// CheckCSRF compares the request token with the session's token.
func CheckCSRF(p Principal, got string) bool {
	return got != "" && subtle.ConstantTimeCompare([]byte(p.CSRFToken), []byte(got)) == 1
}

// Logout revokes the login session.
func (s *Service) Logout(ctx context.Context, p Principal, ip string) error {
	err := s.store.DeleteAuthSession(ctx, p.TokenHash)
	s.audit(ctx, &p.User.ID, "auth.logout", p.User.Username, "success", ip, nil)
	return err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
