package unit_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

type guideRuntime struct {
	*fakeRuntime
	mu       sync.Mutex
	requests []sandbox.ExecRequest
	refs     []sandbox.Ref
	result   sandbox.ExecResult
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
