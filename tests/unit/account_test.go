package unit_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/ports"
)

const adminPW = "admin-password-for-tests"

// newAdmin creates an administrator the way install.sh does (must change
// the password on first login) and returns a logged-in principal after
// that change, so tests start from a usable admin.
func newAdmin(t *testing.T, e *env, name string) app.Principal {
	t.Helper()
	ctx := context.Background()
	if _, err := e.svc.CreateUserWith(ctx, app.NewUser{Username: name, Password: adminPW, Role: ports.RoleAdmin, MustChangePassword: true}); err != nil {
		t.Fatal(err)
	}
	l, err := e.svc.Login(ctx, name, adminPW, "10.0.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	if !l.User.MustChangePassword {
		t.Fatal("a bootstrapped admin must be forced to change the password")
	}
	p, err := e.svc.Authenticate(ctx, l.Token)
	if err != nil {
		t.Fatal(err)
	}
	l2, err := e.svc.ChangePassword(ctx, p, adminPW, adminPW+"-changed", "10.0.0.1", "ua")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := e.svc.Authenticate(ctx, l2.Token)
	if err != nil {
		t.Fatal(err)
	}
	return p2
}

func loginAs(t *testing.T, e *env, name, pw string) app.Principal {
	t.Helper()
	l, err := e.svc.Login(context.Background(), name, pw, "10.0.0.2", "ua")
	if err != nil {
		t.Fatalf("login %s: %v", name, err)
	}
	p, err := e.svc.Authenticate(context.Background(), l.Token)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUsernamesKeepCaseButAreUniqueIgnoringCase(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	if _, err := e.svc.CreateUser(ctx, "Super_User1", "correct-horse-battery"); err != nil {
		t.Fatalf("mixed-case usernames must be accepted: %v", err)
	}
	if _, err := e.svc.CreateUser(ctx, "super_user1", "correct-horse-battery"); !errors.Is(err, app.ErrBadRequest) {
		t.Fatalf("same name in another case must conflict: %v", err)
	}
	p := loginAs(t, e, "SUPER_USER1", "correct-horse-battery")
	if p.User.Username != "Super_User1" {
		t.Fatalf("stored name must keep its case: %q", p.User.Username)
	}
	for _, bad := range []string{"ab", "with space", "日本語ユーザー", "a/b", strings.Repeat("a", 33)} {
		if _, err := e.svc.CreateUser(ctx, bad, "correct-horse-battery"); !errors.Is(err, app.ErrBadRequest) {
			t.Errorf("%q must be rejected: %v", bad, err)
		}
	}
}

func TestOnlyAdminsCreateUsersAndNewUsersMustChangePassword(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	admin := newAdmin(t, e, "Root_Admin")
	alice := loginAs(t, e, "alice", "correct-horse-battery")

	in := app.NewUser{Username: "bob", DisplayName: "ボブ", Password: "temporary-pass-123", Role: ports.RoleUser}
	if _, err := e.svc.AdminCreateUser(ctx, alice, in, "10.0.0.2"); !errors.Is(err, app.ErrForbidden) {
		t.Fatalf("a normal user must not create users: %v", err)
	}
	if _, err := e.svc.ListUsers(ctx, alice); !errors.Is(err, app.ErrForbidden) {
		t.Fatalf("a normal user must not list users: %v", err)
	}
	u, err := e.svc.AdminCreateUser(ctx, admin, in, "10.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if !u.MustChangePassword || u.Role != ports.RoleUser || u.DisplayName != "ボブ" {
		t.Fatalf("created user %+v", u)
	}
	if _, err := e.svc.AdminCreateUser(ctx, admin, app.NewUser{Username: "carol", Password: "short", Role: ports.RoleUser}, ""); !errors.Is(err, app.ErrBadRequest) {
		t.Fatalf("the password policy applies to admin-created users: %v", err)
	}
	if _, err := e.svc.AdminCreateUser(ctx, admin, app.NewUser{Username: "dave", Password: "temporary-pass-123", Role: "root"}, ""); !errors.Is(err, app.ErrBadRequest) {
		t.Fatalf("unknown roles must be rejected: %v", err)
	}
	list, err := e.svc.ListUsers(ctx, admin)
	if err != nil || len(list) != 3 {
		t.Fatalf("list: %d %v", len(list), err)
	}
	for _, x := range list {
		if x.PasswordHash != "" {
			t.Fatal("ListUsers must not return password hashes")
		}
	}
	var n int
	_ = e.db.QueryRow("SELECT COUNT(*) FROM audit_events WHERE action='user.create' AND outcome='success'").Scan(&n)
	if n < 2 {
		t.Fatalf("user creation must be audited, got %d events", n)
	}
}

func TestChangePasswordChecksCurrentRotatesSessionAndIsRateLimited(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	p1 := loginAs(t, e, "alice", "correct-horse-battery")
	p2 := loginAs(t, e, "alice", "correct-horse-battery")

	if _, err := e.svc.ChangePassword(ctx, p1, "correct-horse-battery", "short", "", ""); !errors.Is(err, app.ErrBadRequest) {
		t.Fatalf("policy: %v", err)
	}
	if _, err := e.svc.ChangePassword(ctx, p1, "correct-horse-battery", "correct-horse-battery", "", ""); !errors.Is(err, app.ErrBadRequest) {
		t.Fatalf("the new password must differ: %v", err)
	}
	if _, err := e.svc.ChangePassword(ctx, p1, "wrong-password-xx", "brand-new-password", "", ""); !errors.Is(err, app.ErrUnauthorized) {
		t.Fatalf("wrong current password: %v", err)
	}
	l, err := e.svc.ChangePassword(ctx, p1, "correct-horse-battery", "brand-new-password", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if l.Token == "" || app.HashToken(l.Token) == p1.TokenHash || l.CSRFToken == p1.CSRFToken {
		t.Fatal("a password change must issue a new session and CSRF token")
	}
	for i, old := range []app.Principal{p1, p2} {
		if _, err := e.store.AuthSessionByHash(ctx, old.TokenHash); !errors.Is(err, ports.ErrNotFound) {
			t.Fatalf("old session %d must be revoked after a password change", i)
		}
	}
	if _, err := e.svc.Login(ctx, "alice", "correct-horse-battery", "", ""); !errors.Is(err, app.ErrUnauthorized) {
		t.Fatal("the old password must stop working")
	}
	p := loginAs(t, e, "alice", "brand-new-password")
	for i := 0; i < 3; i++ {
		_, _ = e.svc.ChangePassword(ctx, p, "guess-number-"+string(rune('a'+i)), "another-new-password", "", "")
	}
	if _, err := e.svc.ChangePassword(ctx, p, "brand-new-password", "another-new-password", "", ""); !errors.Is(err, app.ErrRateLimited) {
		t.Fatalf("guessing the current password must be rate limited like login: %v", err)
	}
}

func TestDisplayNameRules(t *testing.T) {
	e := newEnv(t, nil)
	ctx := context.Background()
	p := loginAs(t, e, "alice", "correct-horse-battery")
	u, err := e.svc.UpdateDisplayName(ctx, p, "  わたよし  ", "")
	if err != nil || u.DisplayName != "わたよし" {
		t.Fatalf("trimmed display name: %q %v", u.DisplayName, err)
	}
	for _, bad := range []string{strings.Repeat("あ", 33), "tab\tname", "line\nbreak", "\u202eevil"} {
		if _, err := e.svc.UpdateDisplayName(ctx, p, bad, ""); !errors.Is(err, app.ErrBadRequest) {
			t.Errorf("%q must be rejected: %v", bad, err)
		}
	}
	u, err = e.svc.UpdateDisplayName(ctx, p, "", "")
	if err != nil || u.DisplayName != "" {
		t.Fatalf("an empty display name falls back to the username: %v", err)
	}
}
