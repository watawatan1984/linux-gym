package httpapi

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
)

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": s.o.Version})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	res := map[string]string{}
	ok := true
	for name, check := range s.o.Ready {
		if err := check(ctx); err != nil {
			res[name] = "fail"
			ok = false
			s.log.Warn("readiness check failed", "check", name, "err", err)
		} else {
			res[name] = "ok"
		}
	}
	status := http.StatusOK
	if !ok {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, map[string]any{"ready": ok, "checks": res})
}

type userView struct {
	ID                 int64  `json:"id"`
	Username           string `json:"username"`
	DisplayName        string `json:"display_name"`
	Role               string `json:"role"`
	MustChangePassword bool   `json:"must_change_password"`
	DailyGoal          int    `json:"daily_goal"`
}

func viewOf(u ports.User) userView {
	return userView{u.ID, u.Username, u.DisplayName, u.Role, u.MustChangePassword, u.DailyGoalCount}
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	l, err := s.svc.Login(r.Context(), in.Username, in.Password, s.clientIP(r), r.UserAgent())
	if errors.Is(err, app.ErrUnauthorized) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "ユーザー名またはパスワードが違います")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.setSessionCookie(w, l)
	writeJSON(w, http.StatusOK, map[string]any{"user": viewOf(l.User), "csrf_token": l.CSRFToken})
}

func (s *Server) setSessionCookie(w http.ResponseWriter, l app.Login) {
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(), Value: l.Token, Path: "/", HttpOnly: true,
		Secure: s.o.SecureCookie, SameSite: http.SameSiteStrictMode, Expires: l.ExpiresAt})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	l, err := s.svc.ChangePassword(r.Context(), p, in.Current, in.New, s.clientIP(r), r.UserAgent())
	if errors.Is(err, app.ErrUnauthorized) {
		writeError(w, http.StatusBadRequest, "wrong_current_password", "現在のパスワードが違います")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.setSessionCookie(w, l)
	writeJSON(w, http.StatusOK, map[string]any{"user": viewOf(l.User), "csrf_token": l.CSRFToken})
}

func (s *Server) updateProfile(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		DisplayName string `json:"display_name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	u, err := s.svc.UpdateDisplayName(r.Context(), p, in.DisplayName, s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": viewOf(u)})
}

type adminUserView struct {
	userView
	Disabled  bool      `json:"disabled"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) adminListUsers(w http.ResponseWriter, r *http.Request, p app.Principal) {
	list, err := s.svc.ListUsers(r.Context(), p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]adminUserView, 0, len(list))
	for _, u := range list {
		out = append(out, adminUserView{viewOf(u), u.Disabled, u.CreatedAt})
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out})
}

func (s *Server) adminCreateUser(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
		Role        string `json:"role"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	u, err := s.svc.AdminCreateUser(r.Context(), p, app.NewUser{Username: in.Username, DisplayName: in.DisplayName,
		Password: in.Password, Role: in.Role}, s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": viewOf(u)})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, p app.Principal) {
	if err := s.svc.Logout(r.Context(), p, s.clientIP(r)); err != nil {
		s.fail(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(), Value: "", Path: "/", HttpOnly: true, Secure: s.o.SecureCookie,
		SameSite: http.SameSiteStrictMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, _ *http.Request, p app.Principal) {
	writeJSON(w, http.StatusOK, map[string]any{"user": viewOf(p.User), "csrf_token": p.CSRFToken})
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, p app.Principal) {
	d, err := s.svc.Dashboard(r.Context(), p.User)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) activeSession(w http.ResponseWriter, r *http.Request, p app.Principal) {
	l, err := s.svc.ActiveSession(r.Context(), p.User.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if l == nil {
		writeJSON(w, http.StatusOK, map[string]any{"session": nil})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session": app.SessionRef(*l)})
}

func (s *Server) endSession(w http.ResponseWriter, r *http.Request, p app.Principal) {
	if err := s.svc.EndSession(r.Context(), p.User.ID, r.PathValue("id")); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) startDrillSet(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Level string `json:"level"`
	}
	if r.ContentLength != 0 && !decodeJSON(w, r, &in) {
		return
	}
	v, err := s.svc.StartDrillSet(r.Context(), p.User, in.Level, s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) drillState(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.DrillState(r.Context(), p.User, r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) drillVerify(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.VerifyDrill(r.Context(), p.User, r.PathValue("id"), s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) drillHint(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.DrillHint(r.Context(), p.User, r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) drillAnswer(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		ContentID string `json:"content_id"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	answer, err := s.svc.RevealDrillAnswer(r.Context(), p.User, r.PathValue("id"), in.ContentID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (s *Server) drillSkip(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.SkipDrill(r.Context(), p.User, r.PathValue("id"), s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) drillReset(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.ResetDrill(r.Context(), p.User, r.PathValue("id"), s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) reflexOverview(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.ReflexOverview(r.Context(), p.User)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) startReflexRound(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Level string `json:"level"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	v, err := s.svc.StartReflexRound(r.Context(), p.User, in.Level)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) reflexAttempt(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in app.ReflexAnswer
	if !decodeJSON(w, r, &in) {
		return
	}
	v, err := s.svc.AnswerReflex(r.Context(), p.User, r.PathValue("card"), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) reflexReveal(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Variant int `json:"variant"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	v, err := s.svc.RevealReflex(r.Context(), p.User, r.PathValue("card"), in.Variant)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) listScenarios(w http.ResponseWriter, r *http.Request, p app.Principal) {
	list, err := s.svc.ListScenarios(r.Context(), p.User.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if list == nil {
		list = []app.ScenarioSummary{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"scenarios": list, "enabled": s.svc.ScenariosEnabled()})
}

func (s *Server) startScenario(w http.ResponseWriter, r *http.Request, p app.Principal) {
	id := r.PathValue("contentId")
	if !content.ValidID(id) {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid scenario id")
		return
	}
	var in struct {
		Mode string `json:"mode"`
	}
	in.Mode = app.ScenarioModeNormal
	if r.ContentLength != 0 && !decodeJSON(w, r, &in) {
		return
	}
	v, err := s.svc.StartScenarioWithMode(r.Context(), p.User, id, in.Mode, s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *Server) scenarioState(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.ScenarioState(r.Context(), p.User, r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) scenarioGuide(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Step       *int   `json:"step"`
		Command    string `json:"command"`
		Generation *int   `json:"generation"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.Step == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "missing guide step")
		return
	}
	res, err := s.svc.SubmitScenarioGuide(r.Context(), p.User, r.PathValue("id"), *in.Step, in.Command, in.Generation)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) scenarioHint(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Level int `json:"level"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	v, err := s.svc.ScenarioHint(r.Context(), p.User, r.PathValue("id"), in.Level)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) scenarioVerify(w http.ResponseWriter, r *http.Request, p app.Principal) {
	res, v, err := s.svc.VerifyScenario(r.Context(), p.User, r.PathValue("id"), s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": res, "state": v})
}

func (s *Server) scenarioQuiz(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		Choice int `json:"choice"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	res, err := s.svc.AnswerQuiz(r.Context(), p.User, r.PathValue("id"), in.Choice, s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) scenarioReset(w http.ResponseWriter, r *http.Request, p app.Principal) {
	v, err := s.svc.ResetScenario(r.Context(), p.User, r.PathValue("id"), s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) dictionaryList(w http.ResponseWriter, r *http.Request, _ app.Principal) {
	q := r.URL.Query()
	query, cat := q.Get("q"), q.Get("category")
	if len(query) > 200 || (cat != "" && !content.DictionaryCategories[cat]) {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid query")
		return
	}
	list := s.svc.SearchDictionary(query, cat)
	if list == nil {
		list = []content.DictionaryEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": list})
}

func (s *Server) dictionaryGet(w http.ResponseWriter, r *http.Request, _ app.Principal) {
	e, err := s.svc.Catalog().DictionaryEntry(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "no such entry")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *Server) startSandbox(w http.ResponseWriter, r *http.Request, p app.Principal) {
	l, err := s.svc.StartSandbox(r.Context(), p.User.ID, s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"session_id": l.ID, "status": l.Status})
}

func (s *Server) startPractice(w http.ResponseWriter, r *http.Request, p app.Principal) {
	var in struct {
		ReplaceSessionID string `json:"replace_session_id"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	l, err := s.svc.StartPractice(r.Context(), p.User.ID, r.PathValue("lesson"), in.ReplaceSessionID, s.clientIP(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"session_id": l.ID, "status": l.Status})
}

// spa serves the embedded single-page app with an index.html fallback for
// client-side routes. Hashed assets are cached immutably.
func (s *Server) spa(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	if s.o.UI == nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("linux-gym: the web UI was not built into this binary (run `make web-build`).\n"))
		return
	}
	p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if p != "" && p != "index.html" {
		if st, err := fs.Stat(s.o.UI, p); err == nil && !st.IsDir() {
			if strings.HasPrefix(p, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			http.ServeFileFS(w, r, s.o.UI, p)
			return
		}
		if strings.HasPrefix(p, "assets/") || path.Ext(p) != "" {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, s.o.UI, "index.html")
}
