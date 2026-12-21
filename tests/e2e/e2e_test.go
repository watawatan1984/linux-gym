//go:build e2e

// End-to-end test: real HTTP server, real SQLite, real Docker sandbox,
// WebSocket terminal driven exactly like the browser client does.
package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
	"github.com/watawatan1984/linux-gym/src/infrastructure/dockerapi"
	"github.com/watawatan1984/linux-gym/src/infrastructure/sqlite"
	"github.com/watawatan1984/linux-gym/src/interface/httpapi"
)

type client struct {
	t      *testing.T
	base   string
	origin string
	http   *http.Client
	csrf   string
}

func (c *client) do(method, path string, body any, wantStatus int, out any) {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, rd)
	req.Header.Set("Origin", c.origin)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != wantStatus {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, resp.StatusCode, wantStatus, raw)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			c.t.Fatalf("decode %s: %v: %s", path, err, raw)
		}
	}
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, origin: base, http: &http.Client{Jar: jar, Timeout: 2 * time.Minute}}
}

func (c *client) login(user, pw string) {
	var out struct {
		CSRF string `json:"csrf_token"`
	}
	c.do("POST", "/api/auth/login", map[string]string{"username": user, "password": pw}, 200, &out)
	c.csrf = out.CSRF
}

func setup(t *testing.T) (*httptest.Server, *app.Service) {
	t.Helper()
	rt := dockerapi.NewRuntime("/var/run/docker.sock")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rt.Ping(ctx); err != nil {
		if os.Getenv("LINUXGYM_REQUIRE_DOCKER") == "1" {
			t.Fatalf("docker unavailable: %v", err)
		}
		t.Skipf("docker unavailable: %v", err)
	}
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "e2e.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := sqlite.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	holder := &app.CatalogHolder{}
	holder.Set(cat)
	image := os.Getenv("LINUXGYM_TEST_DRILL_IMAGE")
	if image == "" {
		image = "linuxgym-drill:dev"
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := app.New(app.Deps{Store: sqlite.NewStore(db), Catalog: holder, DrillRT: rt, Log: log, Limits: app.Limits{
		MaxActiveSessions: 2, IdleTimeout: 30 * time.Minute, MaxLifetime: 4 * time.Hour, DrillImage: image,
		DrillMemory: 256 << 20, DrillCPUs: 1, DrillPids: 128, AuthIdleTTL: time.Hour, AuthAbsoluteTTL: 24 * time.Hour,
		LoginMaxFails: 5, LoginFailWindow: 15 * time.Minute, Location: time.UTC,
	}})
	srv := httptest.NewUnstartedServer(nil)
	srv.Start()
	origin, _ := url.Parse(srv.URL)
	srv.Config.Handler = httpapi.New(httpapi.Options{Service: svc, Log: log, Origin: origin, Ready: map[string]httpapi.Readiness{}})
	t.Cleanup(func() {
		srv.Close()
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		svc.Reap(ctx)
		active, _ := sqlite.NewStore(db).ActiveLabSessions(ctx)
		for _, l := range active {
			_ = svc.EndSession(ctx, l.UserID, l.ID)
		}
	})
	return srv, svc
}

type drillView struct {
	SessionID string `json:"session_id"`
	Status    string `json:"status"`
	Position  int    `json:"position"`
	Item      *struct {
		ID string `json:"id"`
	} `json:"item"`
}

func dialTerminal(t *testing.T, c *client, sid string) *websocket.Conn {
	t.Helper()
	u, _ := url.Parse(c.base)
	hdr := http.Header{"Origin": {c.origin}}
	for _, ck := range c.http.Jar.Cookies(u) {
		hdr.Add("Cookie", ck.Name+"="+ck.Value)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(c.base, "http", "ws", 1)+"/ws/terminal/"+sid, &websocket.DialOptions{HTTPHeader: hdr})
	if err != nil {
		t.Fatalf("dial terminal: %v", err)
	}
	b, _ := json.Marshal(map[string]any{"type": "resize", "cols": 120, "rows": 40})
	if err := ws.Write(ctx, websocket.MessageText, b); err != nil {
		t.Fatal(err)
	}
	return ws
}

// readUntil reads terminal output until it contains want.
func readUntil(t *testing.T, ws *websocket.Conn, want string, timeout time.Duration) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var out strings.Builder
	for {
		typ, data, err := ws.Read(ctx)
		if err != nil {
			t.Fatalf("waiting for %q: %v; got %q", want, err, out.String())
		}
		if typ == websocket.MessageBinary {
			out.Write(data)
			if strings.Contains(out.String(), want) {
				return out.String()
			}
		}
	}
}

func send(t *testing.T, ws *websocket.Conn, s string) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"type": "input", "data": s})
	if err := ws.Write(context.Background(), websocket.MessageText, b); err != nil {
		t.Fatal(err)
	}
}

func TestDrillFlowThroughBrowserProtocol(t *testing.T) {
	srv, svc := setup(t)
	ctx := context.Background()
	if _, err := svc.CreateUser(ctx, "alice", "correct-horse-battery"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateUser(ctx, "mallory", "another-long-password"); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv.URL)
	c.do("GET", "/api/dashboard", nil, 401, nil)
	c.do("POST", "/api/auth/login", map[string]string{"username": "alice", "password": "wrong-password-123"}, 401, nil)
	c.login("alice", "correct-horse-battery")

	// CSRF protections.
	saved := c.csrf
	c.csrf = ""
	c.do("POST", "/api/drills/sets", nil, 403, nil)
	c.csrf, c.origin = saved, "http://evil.example"
	c.do("POST", "/api/drills/sets", nil, 403, nil)
	c.origin = srv.URL

	var v drillView
	c.do("POST", "/api/drills/sets", nil, 201, &v)
	if v.Status != "running" || v.Item == nil || v.Item.ID != "drill-file-ops-001" {
		t.Fatalf("unexpected first item: %+v", v)
	}

	// Another user cannot see or attach to alice's session.
	m := newClient(t, srv.URL)
	m.login("mallory", "another-long-password")
	m.do("GET", "/api/drills/sessions/"+v.SessionID, nil, 404, nil)
	m.do("POST", "/api/drills/sessions/"+v.SessionID+"/verify", nil, 404, nil)
	mws := dialTerminal(t, m, v.SessionID)
	if _, _, err := mws.Read(ctx); websocket.CloseStatus(err) != 4404 {
		t.Fatalf("other user's terminal: want close 4404, got %v", err)
	}

	// Unsolved: verify fails with an explanation.
	var res struct {
		Passed bool      `json:"passed"`
		Output string    `json:"output"`
		State  drillView `json:"state"`
	}
	c.do("POST", "/api/drills/sessions/"+v.SessionID+"/verify", nil, 200, &res)
	if res.Passed || res.Output == "" {
		t.Fatalf("expected failing verify with output, got %+v", res)
	}

	// Solve it in the terminal as the learner.
	ws := dialTerminal(t, c, v.SessionID)
	send(t, ws, "whoami; mkdir -p /workspace/app/releases/2026-12 && echo DONE-$((6*7))\r")
	out := readUntil(t, ws, "DONE-42", 20*time.Second)
	if !strings.Contains(out, "ubuntu") {
		t.Errorf("shell should run as the learner, output %q", out)
	}
	c.do("POST", "/api/drills/sessions/"+v.SessionID+"/verify", nil, 200, &res)
	if !res.Passed || res.State.Position != 1 || res.State.Item == nil || res.State.Item.ID == "drill-file-ops-001" {
		t.Fatalf("expected pass and advance, got %+v", res)
	}
	// The old shell was killed when the next item was prepared.
	rctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	for {
		if _, _, err := ws.Read(rctx); err != nil {
			break
		}
	}
	cancel()
	// The workspace of the next item does not contain the previous answer.
	ws2 := dialTerminal(t, c, v.SessionID)
	send(t, ws2, "test -e /workspace/app && echo LEAK || echo CLEAN-OK\r")
	readUntil(t, ws2, "CLEAN-OK", 20*time.Second)
	ws2.CloseNow()

	// Dashboard reflects progress.
	var d struct {
		TodaySolved int `json:"today_solved"`
	}
	c.do("GET", "/api/dashboard", nil, 200, &d)
	if d.TodaySolved != 1 {
		t.Fatalf("today_solved = %d, want 1", d.TodaySolved)
	}

	// Ending the session destroys the container and closes terminals.
	ws3 := dialTerminal(t, c, v.SessionID)
	readUntil(t, ws3, "$", 20*time.Second)
	c.do("DELETE", "/api/sessions/"+v.SessionID, nil, 204, nil)
	rctx, cancel = context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	for {
		if _, _, err := ws3.Read(rctx); err != nil {
			break
		}
	}
	c.do("POST", "/api/drills/sessions/"+v.SessionID+"/verify", nil, 409, nil)
	c.do("POST", "/api/auth/logout", nil, 204, nil)
	c.do("GET", "/api/dashboard", nil, 401, nil)
}

func TestLoginRateLimit(t *testing.T) {
	srv, svc := setup(t)
	if _, err := svc.CreateUser(context.Background(), "bob", "correct-horse-battery"); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv.URL)
	for i := 0; i < 5; i++ {
		c.do("POST", "/api/auth/login", map[string]string{"username": "bob", "password": "nope-nope-nope"}, 401, nil)
	}
	// Even the right password is refused while locked out.
	c.do("POST", "/api/auth/login", map[string]string{"username": "bob", "password": "correct-horse-battery"}, 429, nil)
}

// A user who still has to replace a temporary password gets no shell, even
// with a valid session: the terminal follows the same rule as the API.
func TestTerminalRefusedUntilForcedPasswordChange(t *testing.T) {
	srv, svc := setup(t)
	if _, err := svc.CreateUserWith(context.Background(), app.NewUser{Username: "Fresh_User", Password: "temporary-pass-123", MustChangePassword: true}); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv.URL)
	c.login("fresh_user", "temporary-pass-123")
	c.do("GET", "/api/dashboard", nil, 403, nil)
	u, _ := url.Parse(c.base)
	hdr := http.Header{"Origin": {c.origin}}
	for _, ck := range c.http.Jar.Cookies(u) {
		hdr.Add("Cookie", ck.Name+"="+ck.Value)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(c.base, "http", "ws", 1)+"/ws/terminal/anything", &websocket.DialOptions{HTTPHeader: hdr})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	_, _, err = ws.Read(ctx)
	if websocket.CloseStatus(err) != 4401 {
		t.Fatalf("want close 4401 before the password change, got %v", err)
	}
}
