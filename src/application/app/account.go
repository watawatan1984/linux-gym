package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/watawatan1984/linux-gym/src/application/ports"
)

// MaxDisplayNameLen is the display name limit in characters.
const MaxDisplayNameLen = 32

// NewUser is the input for creating an account.
type NewUser struct {
	Username           string
	DisplayName        string
	Password           string
	Role               string // ports.RoleAdmin or ports.RoleUser ("" = user)
	MustChangePassword bool
}

// IsAdmin reports whether the principal may manage accounts.
func (p Principal) IsAdmin() bool { return p.User.Role == ports.RoleAdmin }

// ValidateDisplayName trims a display name and checks it: at most 32
// characters, no control or invisible formatting characters (which could
// fake another name, e.g. right-to-left overrides).
func ValidateDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > MaxDisplayNameLen {
		return "", fmt.Errorf("%w: display name must be at most %d characters", ErrBadRequest, MaxDisplayNameLen)
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError {
			return "", fmt.Errorf("%w: display name contains a control character", ErrBadRequest)
		}
	}
	return name, nil
}

// CreateUserWith creates an account. It is the operator's path (CLI,
// installer); the web path is AdminCreateUser, which checks the caller.
func (s *Service) CreateUserWith(ctx context.Context, in NewUser) (int64, error) {
	return s.createUser(ctx, nil, in, "cli")
}

func (s *Service) createUser(ctx context.Context, actor *int64, in NewUser, ip string) (int64, error) {
	username := strings.TrimSpace(in.Username)
	if !ValidUsername(username) {
		return 0, fmt.Errorf("%w: username must be 3-32 chars of A-Z a-z 0-9 . _ -", ErrBadRequest)
	}
	role := in.Role
	if role == "" {
		role = ports.RoleUser
	}
	if role != ports.RoleAdmin && role != ports.RoleUser {
		return 0, fmt.Errorf("%w: role must be admin or user", ErrBadRequest)
	}
	display, err := ValidateDisplayName(in.DisplayName)
	if err != nil {
		return 0, err
	}
	if err := ValidatePassword(in.Password); err != nil {
		return 0, err
	}
	h, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
	if err != nil {
		return 0, err
	}
	id, err := s.store.CreateUser(ctx, ports.NewUserRecord{Username: username, DisplayName: display, PasswordHash: string(h),
		Role: role, MustChangePassword: in.MustChangePassword}, s.clock.Now())
	if errors.Is(err, ports.ErrConflict) {
		return 0, fmt.Errorf("%w: user %q already exists", ErrBadRequest, username)
	}
	if err != nil {
		return 0, err
	}
	by := actor
	if by == nil {
		by = &id
	}
	s.audit(ctx, by, "user.create", username, "success", ip, map[string]any{"role": role, "user_id": id})
	return id, nil
}

// HasAdmin reports whether an enabled administrator exists.
func (s *Service) HasAdmin(ctx context.Context) (bool, error) {
	n, err := s.store.CountAdmins(ctx)
	return n > 0, err
}

func (s *Service) requireAdmin(ctx context.Context, p Principal, action, ip string) error {
	if p.IsAdmin() {
		return nil
	}
	s.audit(ctx, &p.User.ID, action, p.User.Username, "denied", ip, map[string]any{"reason": "not_admin"})
	return ErrForbidden
}

// AdminCreateUser creates an account on behalf of an administrator. The new
// user must change the temporary password on first login.
func (s *Service) AdminCreateUser(ctx context.Context, p Principal, in NewUser, ip string) (ports.User, error) {
	if err := s.requireAdmin(ctx, p, "user.create", ip); err != nil {
		return ports.User{}, err
	}
	in.MustChangePassword = true
	id, err := s.createUser(ctx, &p.User.ID, in, ip)
	if err != nil {
		return ports.User{}, err
	}
	u, err := s.store.UserByID(ctx, id)
	u.PasswordHash = ""
	return u, err
}

// ListUsers lists every account (administrators only).
func (s *Service) ListUsers(ctx context.Context, p Principal) ([]ports.User, error) {
	if err := s.requireAdmin(ctx, p, "user.list", ""); err != nil {
		return nil, err
	}
	return s.store.ListUsers(ctx)
}

// ChangePassword changes the caller's own password after checking the
// current one (rate limited like login). Every session of the user is
// revoked and a new one is issued, so a stolen session cannot outlive the
// change.
func (s *Service) ChangePassword(ctx context.Context, p Principal, current, next, ip, ua string) (Login, error) {
	now := s.clock.Now()
	keys := failureKeys(p.User.Username, ip)
	if err := s.checkFailures(ctx, keys, now); err != nil {
		if errors.Is(err, ErrRateLimited) {
			s.audit(ctx, &p.User.ID, "user.password_change", p.User.Username, "denied", ip, map[string]any{"reason": "rate_limited"})
		}
		return Login{}, err
	}
	if len(current) > 1024 {
		return Login{}, ErrUnauthorized
	}
	if err := ValidatePassword(next); err != nil {
		return Login{}, err
	}
	u, err := s.store.UserByID(ctx, p.User.ID)
	if err != nil {
		return Login{}, ErrUnauthorized
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(current)) != nil {
		if ferr := s.addFailures(ctx, keys, now); ferr != nil {
			return Login{}, ferr
		}
		s.audit(ctx, &u.ID, "user.password_change", u.Username, "failure", ip, map[string]any{"reason": "wrong_current_password"})
		return Login{}, ErrUnauthorized
	}
	if next == current {
		return Login{}, fmt.Errorf("%w: the new password must differ from the current one", ErrBadRequest)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(next), bcryptCost)
	if err != nil {
		return Login{}, err
	}
	var l Login
	err = s.store.WithTx(ctx, func(tx ports.Store) error {
		if err := tx.SetPassword(ctx, u.ID, string(h), false, now); err != nil {
			return err
		}
		if err := tx.DeleteAuthSessionsForUser(ctx, u.ID); err != nil {
			return err
		}
		u.MustChangePassword = false
		var err error
		if l, err = s.newLoginSession(ctx, tx, u, ip, ua, now); err != nil {
			return err
		}
		return tx.ClearLoginFailures(ctx, keys[0])
	})
	if err != nil {
		return Login{}, err
	}
	l.User.PasswordHash = ""
	s.audit(ctx, &u.ID, "user.password_change", u.Username, "success", ip, nil)
	return l, nil
}

// UpdateDisplayName changes the caller's own display name.
func (s *Service) UpdateDisplayName(ctx context.Context, p Principal, name, ip string) (ports.User, error) {
	name, err := ValidateDisplayName(name)
	if err != nil {
		return ports.User{}, err
	}
	if err := s.store.SetDisplayName(ctx, p.User.ID, name, s.clock.Now()); err != nil {
		return ports.User{}, err
	}
	s.audit(ctx, &p.User.ID, "user.profile_update", p.User.Username, "success", ip, map[string]any{"display_name": name})
	u, err := s.store.UserByID(ctx, p.User.ID)
	u.PasswordHash = ""
	return u, err
}

// AuditDenied records a refused administrator action.
func (s *Service) AuditDenied(ctx context.Context, p Principal, action, target, ip string) {
	s.audit(ctx, &p.User.ID, action, target, "denied", ip, map[string]any{"reason": "not_admin"})
}

// ListAllUsers lists every account for the operator's CLI.
func (s *Service) ListAllUsers(ctx context.Context) ([]ports.User, error) {
	return s.store.ListUsers(ctx)
}
