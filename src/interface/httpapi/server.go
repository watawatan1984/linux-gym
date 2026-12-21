// Package httpapi is the HTTP/WebSocket interface: JSON API, terminal
// bridge, health endpoints and the embedded SPA.
package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
)

// Readiness checks a dependency.
type Readiness func(ctx context.Context) error

// Metrics is what the HTTP layer records.
type Metrics interface {
	Inc(name string, labels ...string)
	Observe(name string, seconds float64, labels ...string)
}

// Options configures the server.
type Options struct {
	Service      *app.Service
	Log          *slog.Logger
	Metrics      Metrics
	Origin       *url.URL
	TrustProxy   bool
	SecureCookie bool
	UI           fs.FS // nil when the SPA was not built
	Ready        map[string]Readiness
	Version      string
}

// Server holds handler dependencies.
type Server struct {
	o   Options
	svc *app.Service
	log *slog.Logger
}

const (
	maxBodyBytes = 64 << 10
	csrfHeader   = "X-CSRF-Token"
	cookieSecure = "__Host-lg_session"
	cookieDev    = "lg_session"
)

// New builds the root handler.
func New(o Options) http.Handler {
	s := &Server{o: o, svc: o.Service, log: o.Log}
	mux := http.NewServeMux()
	route := func(pattern string, h http.Handler) { mux.Handle(pattern, s.instrument(pattern, h)) }

	route("GET /healthz", http.HandlerFunc(s.healthz))
	route("GET /readyz", http.HandlerFunc(s.readyz))

	route("POST /api/auth/login", s.sameOrigin(http.HandlerFunc(s.login)))
	route("POST /api/auth/logout", s.authed(s.logout))
	route("GET /api/auth/me", s.authed(s.me))

	route("GET /api/dashboard", s.authed(s.dashboard))
	route("GET /api/sessions/active", s.authed(s.activeSession))
	route("DELETE /api/sessions/{id}", s.authed(s.endSession))

	route("POST /api/drills/sets", s.authed(s.startDrillSet))
	route("GET /api/drills/sessions/{id}", s.authed(s.drillState))
	route("POST /api/drills/sessions/{id}/verify", s.authed(s.drillVerify))
	route("POST /api/drills/sessions/{id}/hint", s.authed(s.drillHint))
	route("POST /api/drills/sessions/{id}/answer", s.authed(s.drillAnswer))
	route("POST /api/drills/sessions/{id}/skip", s.authed(s.drillSkip))
	route("POST /api/drills/sessions/{id}/reset", s.authed(s.drillReset))

	route("GET /api/scenarios", s.authed(s.listScenarios))
	route("POST /api/scenarios/{contentId}/start", s.authed(s.startScenario))
	route("GET /api/scenarios/sessions/{id}", s.authed(s.scenarioState))
	route("POST /api/scenarios/sessions/{id}/hint", s.authed(s.scenarioHint))
	route("POST /api/scenarios/sessions/{id}/verify", s.authed(s.scenarioVerify))
	route("POST /api/scenarios/sessions/{id}/quiz", s.authed(s.scenarioQuiz))
	route("POST /api/scenarios/sessions/{id}/reset", s.authed(s.scenarioReset))

	route("GET /api/dictionary", s.authed(s.dictionaryList))
	route("GET /api/dictionary/{id}", s.authed(s.dictionaryGet))
	route("POST /api/sandbox", s.authed(s.startSandbox))
	route("POST /api/practice/{lesson}/start", s.authed(s.startPractice))

	route("GET /ws/terminal/{id}", http.HandlerFunc(s.terminal))

	route("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "unknown API endpoint")
	}))
	route("/", http.HandlerFunc(s.spa))
	return s.recoverer(s.securityHeaders(mux))
}

// ---- middleware ----

type ctxKey int

const (
	keyRequestID ctxKey = iota
	keyPrincipal
)

type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

// Unwrap lets http.ResponseController (and the websocket hijack) reach the
// underlying writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func newRequestID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (s *Server) instrument(route string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rid := newRequestID()
		w.Header().Set("X-Request-Id", rid)
		ctx := context.WithValue(r.Context(), keyRequestID, rid)
		sw := &statusWriter{ResponseWriter: w}
		h.ServeHTTP(sw, r.WithContext(ctx))
		d := time.Since(start)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		if s.o.Metrics != nil {
			s.o.Metrics.Inc("linuxgym_http_requests_total", "route", route, "code", strconv.Itoa(sw.status))
			s.o.Metrics.Observe("linuxgym_http_request_duration_seconds", d.Seconds(), "route", route)
		}
		if route == "GET /healthz" || route == "GET /readyz" {
			return
		}
		lvl := slog.LevelInfo
		if sw.status >= 500 {
			lvl = slog.LevelError
		}
		s.log.Log(r.Context(), lvl, "http", "request_id", rid, "method", r.Method, "route", route,
			"status", sw.status, "bytes", sw.bytes, "duration_ms", d.Milliseconds(), "ip", s.clientIP(r))
	})
}

func (s *Server) recoverer(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "err", v, "stack", string(debug.Stack()))
				writeError(w, http.StatusInternalServerError, "internal", "internal error")
			}
		}()
		h.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(h http.Handler) http.Handler {
	wsOrigin := "wss://" + s.o.Origin.Host
	if s.o.Origin.Scheme == "http" {
		wsOrigin = "ws://" + s.o.Origin.Host
	}
	csp := strings.Join([]string{
		"default-src 'self'", "script-src 'self'", "style-src 'self' 'unsafe-inline'", "img-src 'self' data:",
		"font-src 'self'", "connect-src 'self' " + wsOrigin, "object-src 'none'", "base-uri 'none'",
		"frame-ancestors 'none'", "form-action 'self'", "manifest-src 'self'",
	}, "; ")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("Content-Security-Policy", csp)
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Referrer-Policy", "no-referrer")
		hd.Set("Cross-Origin-Opener-Policy", "same-origin")
		hd.Set("Cross-Origin-Resource-Policy", "same-origin")
		hd.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		if s.o.Origin.Scheme == "https" {
			hd.Set("Strict-Transport-Security", "max-age=31536000")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			hd.Set("Cache-Control", "no-store")
		}
		h.ServeHTTP(w, r)
	})
}

// clientIP returns the peer address, or the right-most X-Forwarded-For hop
// when the peer is a trusted local proxy (tailscale serve / Caddy).
func (s *Server) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if s.o.TrustProxy {
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
				parts := strings.Split(xff, ",")
				if c := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(c) != nil {
					return c
				}
			}
		}
	}
	return host
}

// originAllowed implements CSRF defence #1: state-changing requests must
// come from our own origin.
func (s *Server) originAllowed(r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" {
		return o == s.o.Origin.Scheme+"://"+s.o.Origin.Host
	}
	return r.Header.Get("Sec-Fetch-Site") == "same-origin"
}

func (s *Server) sameOrigin(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.originAllowed(r) {
			writeError(w, http.StatusForbidden, "bad_origin", "cross-origin request refused")
			return
		}
		h.ServeHTTP(w, r)
	})
}

func (s *Server) cookieName() string {
	if s.o.SecureCookie {
		return cookieSecure
	}
	return cookieDev
}

func (s *Server) principal(r *http.Request) (app.Principal, error) {
	c, err := r.Cookie(s.cookieName())
	if err != nil {
		return app.Principal{}, app.ErrUnauthorized
	}
	return s.svc.Authenticate(r.Context(), c.Value)
}

type authedHandler func(w http.ResponseWriter, r *http.Request, p app.Principal)

// authed enforces authentication, plus Origin and CSRF token checks for
// state-changing methods.
func (s *Server) authed(h authedHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.principal(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "login required")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if !s.originAllowed(r) {
				writeError(w, http.StatusForbidden, "bad_origin", "cross-origin request refused")
				return
			}
			if !app.CheckCSRF(p, r.Header.Get(csrfHeader)) {
				writeError(w, http.StatusForbidden, "bad_csrf", "missing or invalid CSRF token")
				return
			}
		}
		h(w, r.WithContext(context.WithValue(r.Context(), keyPrincipal, p)), p)
	})
}

// ---- helpers ----

type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	var e apiError
	e.Error.Code, e.Error.Message = code, msg
	writeJSON(w, status, e)
}

// fail maps use-case errors to HTTP responses without leaking internals.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	type m struct {
		target error
		status int
		code   string
	}
	for _, x := range []m{
		{app.ErrNotFound, 404, "not_found"}, {app.ErrForbidden, 403, "forbidden"},
		{app.ErrInvalidState, 409, "invalid_state"}, {app.ErrLimitReached, 503, "capacity"},
		{app.ErrFeatureOff, 403, "feature_disabled"}, {app.ErrBadRequest, 400, "bad_request"},
		{app.ErrUnauthorized, 401, "unauthorized"}, {app.ErrRateLimited, 429, "rate_limited"},
		{app.ErrSandboxFailed, 502, "sandbox_failed"},
	} {
		if errors.Is(err, x.target) {
			if x.status >= 500 {
				s.log.Error("request failed", "request_id", r.Context().Value(keyRequestID), "err", err)
			}
			msg := err.Error()
			if x.status == 502 {
				msg = "the lab environment failed; please retry or reset"
			}
			if x.status == 503 {
				w.Header().Set("Retry-After", "30")
			}
			writeError(w, x.status, x.code, msg)
			return
		}
	}
	s.log.Error("request failed", "request_id", r.Context().Value(keyRequestID), "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "internal error")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "bad_content_type", "expected application/json")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "invalid JSON body")
		return false
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		writeError(w, http.StatusBadRequest, "bad_json", "trailing data after JSON body")
		return false
	}
	return true
}
