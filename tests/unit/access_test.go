package unit_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/interface/httpapi"
)

const testOrigin = "https://dojo.example.ts.net"

// session logs in over HTTP and returns the headers that carry the cookie,
// the Origin and the CSRF token, plus the login response body.
func loginHTTP(t *testing.T, h http.Handler, user, pw string) (map[string]string, map[string]any) {
	t.Helper()
	r := do(h, "POST", "/api/auth/login", `{"username":"`+user+`","password":"`+pw+`"}`, map[string]string{"Origin": testOrigin, "Content-Type": "application/json"})
	if r.Code != 200 {
		t.Fatalf("login %s: %d %s", user, r.Code, r.Body)
	}
	var body map[string]any
	_ = json.Unmarshal(r.Body.Bytes(), &body)
	ck := r.Result().Cookies()[0]
	return map[string]string{"Cookie": ck.Name + "=" + ck.Value, "Origin": testOrigin, "Content-Type": "application/json",
		"X-CSRF-Token": body["csrf_token"].(string)}, body
}

func concrete(pattern string) (method, path string) {
	method, path, _ = strings.Cut(pattern, " ")
	for strings.Contains(path, "{") {
		i, j := strings.Index(path, "{"), strings.Index(path, "}")
		path = path[:i] + "x" + path[j+1:]
	}
	return method, path
}

// Every API route except login and the health checks must refuse a request
// without a session, and every admin route must refuse a normal user. The
// route table is the one the server registers, so a new route is covered
// the moment it is added.
func TestEveryRouteIsGuardedByItsAccessLevel(t *testing.T) {
	h, e := newHandler(t, nil)
	user, _ := loginHTTP(t, h, "alice", "correct-horse-battery")
	_ = e
	seen := map[httpapi.Access]int{}
	for _, rt := range httpapi.Routes() {
		seen[rt.Access]++
		method, path := concrete(rt.Pattern)
		if method == "" || strings.HasPrefix(rt.Pattern, "/") {
			continue // catch-all patterns (SPA, unknown API)
		}
		switch rt.Access {
		case httpapi.AccessPublic:
			continue
		case httpapi.AccessTerminal:
			// Tested end to end (tests/e2e): no shell without a session.
			continue
		}
		anon := do(h, method, path, "{}", map[string]string{"Origin": testOrigin, "Content-Type": "application/json"})
		if anon.Code != http.StatusUnauthorized {
			t.Errorf("%s without a session: %d, want 401", rt.Pattern, anon.Code)
		}
		if rt.Access == httpapi.AccessAdmin {
			r := do(h, method, path, "{}", user)
			if r.Code != http.StatusForbidden {
				t.Errorf("%s as a normal user: %d, want 403", rt.Pattern, r.Code)
			}
		}
	}
	if seen[httpapi.AccessAdmin] == 0 || seen[httpapi.AccessUser] == 0 || seen[httpapi.AccessPublic] == 0 {
		t.Fatalf("route table looks wrong: %v", seen)
	}
	for _, rt := range httpapi.Routes() {
		if rt.Access == httpapi.AccessPublic && strings.HasPrefix(rt.Pattern, "GET /api/") {
			t.Errorf("no API read may be public: %s", rt.Pattern)
		}
	}
}

func TestForcedPasswordChangeBlocksEverythingElse(t *testing.T) {
	h, e := newHandler(t, nil)
	ctx := context.Background()
	if _, err := e.svc.CreateUserWith(ctx, app.NewUser{Username: "Boot_Admin", Password: adminPW, Role: ports.RoleAdmin, MustChangePassword: true}); err != nil {
		t.Fatal(err)
	}
	s, body := loginHTTP(t, h, "Boot_Admin", adminPW)
	u := body["user"].(map[string]any)
	if u["must_change_password"] != true || u["role"] != "admin" {
		t.Fatalf("login must report the forced change and the role: %v", u)
	}
	blocked := []struct{ method, path string }{
		{"GET", "/api/dashboard"},
		{"GET", "/api/admin/users"},
		{"GET", "/api/dictionary"},
		{"POST", "/api/practice/log-report/start"},
		{"POST", "/api/drills/sessions/example/answer"},
	}
	for _, route := range blocked {
		if r := do(h, route.method, route.path, "", s); r.Code != 403 || !strings.Contains(r.Body.String(), "password_change_required") {
			t.Errorf("%s %s before the change: %d %s", route.method, route.path, r.Code, r.Body)
		}
	}
	if r := do(h, "GET", "/api/auth/me", "", s); r.Code != 200 {
		t.Fatalf("me must stay reachable: %d", r.Code)
	}
	noCSRF := map[string]string{"Cookie": s["Cookie"], "Origin": testOrigin, "Content-Type": "application/json"}
	if r := do(h, "POST", "/api/account/password", `{"current_password":"`+adminPW+`","new_password":"a-brand-new-admin-pass"}`, noCSRF); r.Code != 403 {
		t.Fatalf("password change without CSRF: %d", r.Code)
	}
	r := do(h, "POST", "/api/account/password", `{"current_password":"`+adminPW+`","new_password":"a-brand-new-admin-pass"}`, s)
	if r.Code != 200 {
		t.Fatalf("password change: %d %s", r.Code, r.Body)
	}
	if do(h, "GET", "/api/dashboard", "", s).Code != 401 {
		t.Fatal("the old session must be revoked after the change")
	}
	var nb map[string]any
	_ = json.Unmarshal(r.Body.Bytes(), &nb)
	ck := r.Result().Cookies()
	if len(ck) == 0 || ck[0].Value == "" || !ck[0].HttpOnly || !ck[0].Secure {
		t.Fatalf("a new session cookie must be set: %+v", ck)
	}
	s2 := map[string]string{"Cookie": ck[0].Name + "=" + ck[0].Value, "Origin": testOrigin, "Content-Type": "application/json", "X-CSRF-Token": nb["csrf_token"].(string)}
	if r := do(h, "GET", "/api/admin/users", "", s2); r.Code != 200 || strings.Contains(r.Body.String(), "password_hash") || strings.Contains(r.Body.String(), "$2a$") {
		t.Fatalf("admin list after the change: %d %s", r.Code, r.Body)
	}
	r = do(h, "POST", "/api/admin/users", `{"username":"bob","display_name":"ボブ","password":"temporary-pass-123","role":"user"}`, s2)
	if r.Code != 201 {
		t.Fatalf("create user: %d %s", r.Code, r.Body)
	}
	if r := do(h, "POST", "/api/admin/users", `{"username":"eve","password":"temporary-pass-123","role":"admin","is_admin":true}`, s2); r.Code != 400 {
		t.Fatalf("unknown fields must be rejected: %d", r.Code)
	}
	bob, bb := loginHTTP(t, h, "bob", "temporary-pass-123")
	if bb["user"].(map[string]any)["must_change_password"] != true {
		t.Fatal("an admin-created user must change the password on first login")
	}
	if r := do(h, "PUT", "/api/account/profile", `{"display_name":"ボブ2"}`, bob); r.Code != 403 {
		t.Fatalf("profile edits wait for the password change too: %d", r.Code)
	}
}

func TestProfileUpdateOverHTTP(t *testing.T) {
	h, _ := newHandler(t, nil)
	s, _ := loginHTTP(t, h, "alice", "correct-horse-battery")
	r := do(h, "PUT", "/api/account/profile", `{"display_name":"アリス"}`, s)
	if r.Code != 200 || !strings.Contains(r.Body.String(), "アリス") {
		t.Fatalf("profile: %d %s", r.Code, r.Body)
	}
	if r := do(h, "GET", "/api/auth/me", "", s); !strings.Contains(r.Body.String(), `"display_name":"アリス"`) {
		t.Fatalf("me must show the new display name: %s", r.Body)
	}
	if r := do(h, "PUT", "/api/account/profile", `{"display_name":"<script>"}`, s); r.Code != 200 {
		t.Fatalf("markup is plain text here (React escapes it): %d", r.Code)
	}
	if r := do(h, "PUT", "/api/account/profile", `{"display_name":"x\u0000y"}`, s); r.Code != 400 {
		t.Fatalf("control characters: %d", r.Code)
	}
}
