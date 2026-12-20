package unit_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/watawatan1984/linux-gym/src/interface/httpapi"
)

func newHandler(t *testing.T, ui fstest.MapFS) (http.Handler, *env) {
	e := newEnv(t, nil)
	origin, _ := url.Parse("https://dojo.example.ts.net")
	opts := httpapi.Options{Service: e.svc, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Origin: origin, SecureCookie: true,
		Ready: map[string]httpapi.Readiness{"db": e.store.Ping, "broken": func(context.Context) error { return errors.New("down") }}}
	if ui != nil {
		opts.UI = ui
	}
	return httpapi.New(opts), e
}

func do(h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSecurityHeadersAndHealth(t *testing.T) {
	h, _ := newHandler(t, nil)
	r := do(h, "GET", "/healthz", "", nil)
	if r.Code != 200 || r.Header().Get("X-Request-Id") == "" {
		t.Fatalf("healthz %d", r.Code)
	}
	for k, want := range map[string]string{
		"X-Frame-Options": "DENY", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer",
		"Strict-Transport-Security": "max-age=31536000",
	} {
		if got := r.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	csp := r.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'self'", "script-src 'self'", "frame-ancestors 'none'", "connect-src 'self' wss://dojo.example.ts.net"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP missing %q: %s", want, csp)
		}
	}
	if r := do(h, "GET", "/readyz", "", nil); r.Code != 503 || !strings.Contains(r.Body.String(), `"broken":"fail"`) {
		t.Fatalf("readyz must fail when a dependency is down: %d %s", r.Code, r.Body)
	}
	if r := do(h, "GET", "/api/nope", "", nil); r.Code != 404 {
		t.Fatalf("unknown api: %d", r.Code)
	}
}

func TestLoginEndpointHardening(t *testing.T) {
	h, _ := newHandler(t, nil)
	good := map[string]string{"Origin": "https://dojo.example.ts.net", "Content-Type": "application/json"}
	if r := do(h, "POST", "/api/auth/login", `{"username":"alice","password":"correct-horse-battery"}`, map[string]string{"Origin": "https://evil.example", "Content-Type": "application/json"}); r.Code != 403 {
		t.Fatalf("cross-origin login: %d", r.Code)
	}
	if r := do(h, "POST", "/api/auth/login", `{"username":"alice","password":"x","admin":true}`, good); r.Code != 400 {
		t.Fatalf("unknown JSON fields must be rejected: %d", r.Code)
	}
	if r := do(h, "POST", "/api/auth/login", `username=alice`, map[string]string{"Origin": "https://dojo.example.ts.net", "Content-Type": "application/x-www-form-urlencoded"}); r.Code != 415 {
		t.Fatalf("non-JSON: %d", r.Code)
	}
	if r := do(h, "POST", "/api/auth/login", `{"username":"`+strings.Repeat("a", 70<<10)+`"}`, good); r.Code != 400 {
		t.Fatalf("oversized body: %d", r.Code)
	}
	r := do(h, "POST", "/api/auth/login", `{"username":"alice","password":"correct-horse-battery"}`, good)
	if r.Code != 200 {
		t.Fatalf("login: %d %s", r.Code, r.Body)
	}
	ck := r.Result().Cookies()[0]
	if ck.Name != "__Host-lg_session" || !ck.HttpOnly || !ck.Secure || ck.SameSite != http.SameSiteStrictMode || ck.Path != "/" || ck.Domain != "" {
		t.Fatalf("cookie attributes: %+v", ck)
	}
	if r.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("API responses must not be cached")
	}
	// Authenticated GET works; POST without CSRF fails.
	auth := map[string]string{"Cookie": ck.Name + "=" + ck.Value, "Origin": "https://dojo.example.ts.net"}
	if r := do(h, "GET", "/api/dashboard", "", auth); r.Code != 200 {
		t.Fatalf("dashboard: %d", r.Code)
	}
	if r := do(h, "POST", "/api/drills/sets", "", auth); r.Code != 403 {
		t.Fatalf("missing CSRF: %d", r.Code)
	}
	if r := do(h, "GET", "/ws/terminal/abc", "", map[string]string{"Origin": "https://evil.example"}); r.Code != 403 {
		t.Fatalf("cross-origin websocket: %d", r.Code)
	}
	if r := do(h, "GET", "/api/dictionary?category=bogus", "", auth); r.Code != 400 {
		t.Fatalf("invalid category: %d", r.Code)
	}
	if r := do(h, "POST", "/api/scenarios/..%2Fx/start", "", auth); r.Code != 403 && r.Code != 400 && r.Code != 404 {
		t.Fatalf("path traversal-ish id: %d", r.Code)
	}
}

func TestSPAServing(t *testing.T) {
	ui := fstest.MapFS{
		"index.html":           {Data: []byte("<html>app</html>")},
		"assets/index-abc.js":  {Data: []byte("js")},
		"manifest.webmanifest": {Data: []byte("{}")},
	}
	h, _ := newHandler(t, ui)
	if r := do(h, "GET", "/drills/123", "", nil); r.Code != 200 || !strings.Contains(r.Body.String(), "app") || r.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("client route fallback: %d %q", r.Code, r.Header().Get("Cache-Control"))
	}
	if r := do(h, "GET", "/assets/index-abc.js", "", nil); r.Code != 200 || !strings.Contains(r.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset caching: %d %q", r.Code, r.Header().Get("Cache-Control"))
	}
	if r := do(h, "GET", "/assets/missing.js", "", nil); r.Code != 404 {
		t.Fatalf("missing asset must 404, got %d", r.Code)
	}
	if r := do(h, "GET", "/../../etc/passwd", "", nil); strings.Contains(r.Body.String(), "root:") || (r.Code != 200 && r.Code != 307 && r.Code != 301) {
		t.Fatalf("traversal: %d", r.Code)
	}
	h2, _ := newHandler(t, nil)
	if r := do(h2, "GET", "/", "", nil); r.Code != 503 {
		t.Fatalf("unbuilt UI: %d", r.Code)
	}
}
