package unit_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/interface/httpapi"
)

type guideRuntime struct {
	*fakeRuntime
	mu       sync.Mutex
	requests []sandbox.ExecRequest
	refs     []sandbox.Ref
	result   sandbox.ExecResult
}

type guideTerminalRuntime struct {
	*guideRuntime
	shellRequests []sandbox.ShellRequest
	makeShell     func(sandbox.ShellRequest) sandbox.Shell
}

func (g *guideTerminalRuntime) Shell(_ context.Context, _ sandbox.Ref, req sandbox.ShellRequest) (sandbox.Shell, error) {
	if g.makeShell != nil {
		return g.makeShell(req), nil
	}
	g.shellRequests = append(g.shellRequests, req)
	return &fakeShell{}, nil
}

func (g *guideRuntime) Exec(ctx context.Context, ref sandbox.Ref, req sandbox.ExecRequest) (sandbox.ExecResult, error) {
	if req.User != sandbox.LearnerUser {
		return g.fakeRuntime.Exec(ctx, ref, req)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, req)
	g.refs = append(g.refs, ref)
	return g.result, nil
}

func TestScenarioGuideObservesTerminalResult(t *testing.T) {
	const id = "ub-04-port-conflict"
	g := &guideTerminalRuntime{guideRuntime: &guideRuntime{fakeRuntime: newFake("incus")}}
	e := newEnv(t, func(d *app.Deps) {
		d.ScenRT = g
		cat := d.Catalog.Get()
		fixture := *cat.Scenarios["ub-01-disk-full"]
		fixture.ID = id
		cat.Scenarios[id] = &fixture
	})
	var resultMu sync.Mutex
	var results []app.ScenarioGuideResult
	onGuide := func(result app.ScenarioGuideResult) {
		resultMu.Lock()
		defer resultMu.Unlock()
		results = append(results, result)
	}
	normal, err := e.svc.StartScenario(ctx, e.user, id, "")
	if err != nil {
		t.Fatal(err)
	}
	sh, err := e.svc.OpenTerminalWithGuide(ctx, e.user, normal.SessionID, 80, 24, "", onGuide)
	if err != nil {
		t.Fatal(err)
	}
	if g.shellRequests[0].OnCommand != nil || g.shellRequests[0].OnCommandStart != nil {
		t.Fatal("normal scenario attached a guide observer")
	}
	_ = sh.Close()

	v, err := e.svc.StartScenarioWithMode(ctx, e.user, id, app.ScenarioModeGuide, "")
	if err != nil {
		t.Fatal(err)
	}
	bob := e.newUser(t, "bob")
	if _, err := e.svc.OpenTerminalWithGuide(ctx, bob, v.SessionID, 80, 24, "", onGuide); !errors.Is(err, app.ErrNotFound) || len(g.shellRequests) != 1 {
		t.Fatalf("another user's terminal attached: %v, requests %d", err, len(g.shellRequests))
	}
	sh, err = e.svc.OpenTerminal(ctx, e.user, v.SessionID, 80, 24, "")
	if err != nil {
		t.Fatal(err)
	}
	if g.shellRequests[1].OnCommand != nil {
		t.Fatal("legacy terminal attached a guide observer")
	}
	_ = sh.Close()

	attach := func() sandbox.ShellRequest {
		t.Helper()
		sh, err := e.svc.OpenTerminalWithGuide(ctx, e.user, v.SessionID, 80, 24, "", onGuide)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = sh.Close() })
		req := g.shellRequests[len(g.shellRequests)-1]
		if req.OnCommand == nil || req.OnCommandStart == nil {
			t.Fatal("guide terminal missing command observer")
		}
		return req
	}
	terminal := attach()
	observe := terminal.OnCommand
	command := v.Guide.Current.Command
	if v.Guide.Current.Meaning == "" {
		t.Fatal("current guide step is missing a command explanation")
	}
	terminal.OnCommandStart("pwd")
	if len(results) != 1 || results[0].Accepted || results[0].State.Guide.Step != 0 ||
		results[0].CommandFeedback.Status != "running" || results[0].CommandFeedback.Command != "pwd" || results[0].CommandFeedback.Explanation == "" {
		t.Fatalf("missing preliminary guidance: %+v", results)
	}
	good := sandbox.ExecResult{ExitCode: 3, Output: []byte("Active: failed\r\n")}
	observe("pwd", sandbox.ExecResult{Output: []byte("/home/ubuntu\r\n")})
	if len(results) != 2 || results[1].Accepted || results[1].State.Guide.Step != 0 || results[1].CommandFeedback.Status != "other" || results[1].Message == "" {
		t.Fatalf("unrelated command did not yield a useful response: %+v", results)
	}
	failed := sandbox.ExecResult{ExitCode: 127, Output: []byte("command unavailable\r\n")}
	observe(command, failed)
	if len(results) != 3 || results[2].Accepted || results[2].State.Guide.Step != 0 || results[2].Output != string(failed.Output) || results[2].CommandFeedback.Status != "failed" || !strings.Contains(results[2].Message, "見つかりません") {
		t.Fatalf("failed execution feedback: %+v", results)
	}
	otherTerminal := attach().OnCommand
	var observers sync.WaitGroup
	observers.Go(func() { observe("systemctl --no-pager status dojo-api.service", good) })
	observers.Go(func() { otherTerminal(command, good) })
	observers.Wait()
	if len(results) != 5 || results[3].Accepted == results[4].Accepted || results[3].State.Guide.Step != 1 || results[4].State.Guide.Step != 1 {
		t.Fatalf("expected nonzero exit did not advance: %+v", results)
	}
	observe(command, good)
	if len(results) != 6 || results[5].Accepted || results[5].State.Guide.Step != 1 {
		t.Fatalf("repeating an old command did not stay on the current step: %+v", results)
	}
	current, err := e.svc.ScenarioState(ctx, e.user, v.SessionID)
	if err != nil || current.Guide == nil || current.Guide.Step != 1 {
		t.Fatalf("successful progress was not persisted: %+v, %v", current, err)
	}
	reset, err := e.svc.ResetScenario(ctx, e.user, v.SessionID, "")
	if err != nil || reset.Guide == nil || reset.Guide.Step != 0 || reset.Guide.Generation != v.Guide.Generation+1 {
		t.Fatalf("reset guide: %+v, %v", reset, err)
	}
	terminal.OnCommandStart(command)
	observe(command, good)
	current, err = e.svc.ScenarioState(ctx, e.user, v.SessionID)
	if err != nil || current.Guide == nil || current.Guide.Step != 0 || len(results) != 6 {
		t.Fatalf("pre-reset terminal changed new progress: %+v, %v, results %+v", current, err, results)
	}
	observe = attach().OnCommand
	observe(command, good)
	if len(results) != 7 || !results[6].Accepted || results[6].State.Guide.Generation != reset.Guide.Generation {
		t.Fatalf("new terminal missing reset generation: %+v", results)
	}
	if err := e.svc.EndSession(ctx, e.user.ID, v.SessionID); err != nil {
		t.Fatal(err)
	}
	observe(results[6].State.Guide.Current.Command, sandbox.ExecResult{})
	if len(results) != 7 {
		t.Fatalf("closed terminal changed finished session: %+v", results)
	}
	if len(g.requests) != 0 {
		t.Fatalf("terminal observer re-ran a command: %+v", g.requests)
	}
}

func TestScenarioGuideTerminalWebSocket(t *testing.T) {
	const output = "HTTP/1.1 500 Internal Server Error\r\n"
	g := &guideTerminalRuntime{
		guideRuntime: &guideRuntime{fakeRuntime: newFake("incus")},
		makeShell: func(req sandbox.ShellRequest) sandbox.Shell {
			r, w := io.Pipe()
			return &guideRelayShell{input: r, write: w, start: req.OnCommandStart, observe: req.OnCommand, output: output}
		},
	}
	e := newEnv(t, func(d *app.Deps) { d.ScenRT = g })
	v, err := e.svc.StartScenarioWithMode(ctx, e.user, "ub-01-disk-full", app.ScenarioModeGuide, "")
	if err != nil {
		t.Fatal(err)
	}
	login, err := e.svc.Login(ctx, e.user.Username, "correct-horse-battery", "", "")
	if err != nil {
		t.Fatal(err)
	}
	origin, _ := url.Parse("https://dojo.example.ts.net")
	srv := httptest.NewServer(httpapi.New(httpapi.Options{Service: e.svc, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Origin: origin, SecureCookie: true}))
	defer srv.Close()
	wsCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(wsCtx, srv.URL+"/ws/terminal/"+v.SessionID, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {origin.String()}, "Cookie": {"__Host-lg_session=" + login.Token}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	read := func(want websocket.MessageType) []byte {
		t.Helper()
		typ, data, err := conn.Read(wsCtx)
		if err != nil || typ != want {
			t.Fatalf("frame type %d, want %d: %s, %v", typ, want, data, err)
		}
		return data
	}
	if err := conn.Write(wsCtx, websocket.MessageText, []byte(`{"type":"resize","cols":80,"rows":24}`)); err != nil {
		t.Fatal(err)
	}
	if got := read(websocket.MessageText); !strings.Contains(string(got), `"state":"connected"`) {
		t.Fatalf("missing connected status: %s", got)
	}
	input, err := json.Marshal(map[string]string{"type": "input", "data": v.Guide.Current.Command + "\r"})
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Write(wsCtx, websocket.MessageText, input); err != nil {
		t.Fatal(err)
	}
	var event struct {
		Type  string                  `json:"type"`
		Guide app.ScenarioGuideResult `json:"guide"`
	}
	if err := json.Unmarshal(read(websocket.MessageText), &event); err != nil || event.Type != "guide" || event.Guide.Accepted || event.Guide.CommandFeedback.Status != "running" {
		t.Fatalf("guide start event: %+v, %v", event, err)
	}
	if got := read(websocket.MessageBinary); string(got) != output {
		t.Fatalf("terminal output %q, want %q", got, output)
	}
	if err := json.Unmarshal(read(websocket.MessageText), &event); err != nil || event.Type != "guide" || !event.Guide.Accepted || event.Guide.State.Guide == nil || event.Guide.State.Guide.Step != 1 || event.Guide.CommandFeedback.Status != "passed" {
		t.Fatalf("guide event: %+v, %v", event, err)
	}
}

type guideRelayShell struct {
	input   *io.PipeReader
	write   *io.PipeWriter
	start   func(string)
	observe func(string, sandbox.ExecResult)
	output  string
	command string
}

func (s *guideRelayShell) Read(buf []byte) (int, error) {
	if s.command != "" {
		s.observe(s.command, sandbox.ExecResult{Output: []byte(s.output)})
		s.command = ""
		return copy(buf, s.output), nil
	}
	n, err := s.input.Read(buf)
	if err != nil {
		return 0, err
	}
	s.command = strings.TrimSpace(string(buf[:n]))
	s.start(s.command)
	return 0, nil
}

func (s *guideRelayShell) Write(p []byte) (int, error)                  { return s.write.Write(p) }
func (s *guideRelayShell) Resize(context.Context, uint16, uint16) error { return nil }
func (s *guideRelayShell) Close() error                                 { return s.input.Close() }

func TestScenarioGuidePersistsOnlyConfirmedProgress(t *testing.T) {
	const id = "ub-04-port-conflict"
	g := &guideRuntime{fakeRuntime: newFake("incus"), result: sandbox.ExecResult{ExitCode: 3, Output: []byte("Active: failed\n")}}
	var deps app.Deps
	e := newEnv(t, func(d *app.Deps) {
		d.ScenRT = g
		cat := d.Catalog.Get()
		fixture := *cat.Scenarios["ub-01-disk-full"]
		fixture.ID = id
		cat.Scenarios[id] = &fixture
		deps = *d
	})
	scenarios, err := e.svc.ListScenarios(ctx, e.user.ID)
	if err != nil || len(scenarios) != 3 || scenarios[0].GuideAvailable || !scenarios[2].GuideAvailable {
		t.Fatalf("guide availability: %+v, %v", scenarios, err)
	}
	v, err := e.svc.StartScenarioWithMode(ctx, e.user, id, app.ScenarioModeGuide, "")
	if err != nil || v.Mode != app.ScenarioModeGuide || v.Guide == nil || v.Guide.Current == nil || v.Guide.Step != 0 || v.Guide.Total < 2 || v.Guide.Completed != "" || len(v.Hints) != 0 {
		t.Fatalf("start guide: %+v, %v", v, err)
	}
	initial := v.Guide
	wrong, err := e.svc.SubmitScenarioGuide(ctx, e.user, v.SessionID, initial.Step, initial.Current.Command+"; echo extra", &initial.Generation)
	if err != nil || wrong.Accepted || wrong.Message == "" || wrong.State.Guide.Step != 0 || len(g.requests) != 0 {
		t.Fatalf("wrong command: %+v, %v, executions %d", wrong, err, len(g.requests))
	}
	bob := e.newUser(t, "bob")
	if _, err := e.svc.SubmitScenarioGuide(ctx, bob, v.SessionID, initial.Step, initial.Current.Command, &initial.Generation); !errors.Is(err, app.ErrNotFound) || len(g.requests) != 0 {
		t.Fatalf("another user's session: %v, executions %d", err, len(g.requests))
	}
	if _, err := e.svc.ScenarioHint(ctx, e.user, v.SessionID, 1); !errors.Is(err, app.ErrInvalidState) {
		t.Fatalf("guide hint returned %v", err)
	}
	good := g.result
	g.result = sandbox.ExecResult{ExitCode: 127, Output: []byte("command unavailable")}
	fail, err := e.svc.SubmitScenarioGuide(ctx, e.user, v.SessionID, initial.Step, initial.Current.Command, &initial.Generation)
	if err != nil || fail.Accepted || fail.State.Guide.Step != 0 || fail.Output != "command unavailable" || fail.Message == "" {
		t.Fatalf("unexpected exit: %+v, %v", fail, err)
	}
	g.result = good
	var outputs [2]app.ScenarioGuideResult
	var errs [2]error
	var wg sync.WaitGroup
	for i := range outputs {
		wg.Go(func() {
			outputs[i], errs[i] = e.svc.SubmitScenarioGuide(ctx, e.user, v.SessionID, initial.Step, "  "+initial.Current.Command+"\n", &initial.Generation)
		})
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || outputs[0].Accepted == outputs[1].Accepted || len(g.requests) != 2 {
		t.Fatalf("concurrent guide submissions: %+v, %v, executions %d", outputs, errs, len(g.requests))
	}
	if ref, req := g.refs[1], g.requests[1]; ref.SessionID != v.SessionID || req.WorkDir != "/home/ubuntu" || req.Cmd[len(req.Cmd)-1] != initial.Current.Command || req.Timeout <= 0 || req.MaxOutput <= 0 {
		t.Fatalf("guide exec ref=%+v request=%+v", ref, req)
	}
	for _, output := range outputs {
		guide := output.State.Guide
		if guide.Step != 1 || guide.Current == nil || guide.Completed == "" || output.Accepted && output.Output != string(good.Output) {
			t.Fatalf("progress response: %+v, %+v", output, guide)
		}
	}
	// A fresh service reads the last completed explanation and current step from the store.
	reload, err := app.New(deps).ScenarioState(ctx, e.user, v.SessionID)
	if err != nil || reload.Guide == nil || reload.Guide.Step != 1 || reload.Guide.Completed != outputs[0].State.Guide.Completed {
		t.Fatalf("reload: %+v, %v", reload, err)
	}
	before, err := json.Marshal(v)
	if err != nil || strings.Contains(string(before), reload.Guide.Current.Command) || strings.Contains(string(before), reload.Guide.Completed) || !strings.Contains(string(before), `"hints":[]`) {
		t.Fatalf("start exposed future instructions, feedback or hints: %s, %v", before, err)
	}
	g.fakeRuntime.verifyPass = true
	if _, graded, err := e.svc.VerifyScenario(ctx, e.user, v.SessionID, ""); err != nil || !graded.Verified || graded.Quiz == nil {
		t.Fatalf("guide uses existing grading: %+v, %v", graded, err)
	}
	reset, err := e.svc.ResetScenario(ctx, e.user, v.SessionID, "")
	if err != nil || reset.Guide == nil || reset.Guide.Step != 0 || reset.Guide.Generation != initial.Generation+1 || reset.Guide.Completed != "" || *reset.Guide.Current != *initial.Current || reset.Verified || reset.Quiz != nil {
		t.Fatalf("reset: %+v, %v", reset, err)
	}
	stale, err := e.svc.SubmitScenarioGuide(ctx, e.user, v.SessionID, initial.Step, initial.Current.Command, &initial.Generation)
	if err != nil || stale.Accepted || stale.State.Guide.Generation != reset.Guide.Generation || len(g.requests) != 2 {
		t.Fatalf("pre-reset request: %+v, %v, executions %d", stale, err, len(g.requests))
	}
}

func TestScenarioGuideHTTPAndLegacyStart(t *testing.T) {
	h, e := newHandler(t, nil)
	const origin = "https://dojo.example.ts.net"
	login, err := e.svc.Login(ctx, e.user.Username, "correct-horse-battery", "", "")
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Origin": origin, "Cookie": "__Host-lg_session=" + login.Token, "X-CSRF-Token": login.CSRFToken}
	const start = "/api/scenarios/ub-01-disk-full/start"
	var v app.ScenarioView
	res := do(h, http.MethodPost, start, "", headers)
	if err := json.Unmarshal(res.Body.Bytes(), &v); res.Code != http.StatusCreated || err != nil || v.Mode != app.ScenarioModeNormal || v.Guide != nil {
		t.Fatalf("bodyless start: %d %s, %v", res.Code, res.Body, err)
	}
	headers["Content-Type"] = "application/json"
	if res := do(h, http.MethodPost, "/api/scenarios/sessions/"+v.SessionID+"/guide", `{"step":0,"generation":0,"command":"df"}`, headers); res.Code != http.StatusConflict {
		t.Fatalf("normal guide submit: %d %s", res.Code, res.Body)
	}
	if res := do(h, http.MethodPost, start, `{"mode":"invalid"}`, headers); res.Code != http.StatusBadRequest {
		t.Fatalf("invalid mode: %d %s", res.Code, res.Body)
	}
	res = do(h, http.MethodPost, start, `{"mode":"guide"}`, headers)
	if err := json.Unmarshal(res.Body.Bytes(), &v); res.Code != http.StatusCreated || err != nil || v.Mode != app.ScenarioModeGuide || v.Guide == nil || v.Guide.Current == nil {
		t.Fatalf("guide start: %d %s, %v", res.Code, res.Body, err)
	}
	path := "/api/scenarios/sessions/" + v.SessionID + "/guide"
	if res := do(h, http.MethodPost, path, `{"generation":0,"command":"df"}`, headers); res.Code != http.StatusBadRequest {
		t.Fatalf("missing step: %d %s", res.Code, res.Body)
	}
	if res := do(h, http.MethodPost, path, `{"step":0,"command":"df"}`, headers); res.Code != http.StatusBadRequest {
		t.Fatalf("missing generation: %d %s", res.Code, res.Body)
	}
	res = do(h, http.MethodPost, path, `{"step":0,"generation":0,"command":"wrong"}`, headers)
	var result app.ScenarioGuideResult
	if err := json.Unmarshal(res.Body.Bytes(), &result); res.Code != http.StatusOK || err != nil || result.Accepted || result.Output != "" || result.Message == "" || result.State.Guide == nil || result.State.Guide.Step != 0 {
		t.Fatalf("wrong guide command: %d %s, %v", res.Code, res.Body, err)
	}
	delete(headers, "X-CSRF-Token")
	if res := do(h, http.MethodPost, path, `{"step":0,"command":"df"}`, headers); res.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF: %d %s", res.Code, res.Body)
	}
}
