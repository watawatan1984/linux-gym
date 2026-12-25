package unit_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/srs"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
)

func TestReadyDrillsHaveAnswers(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	for id, d := range cat.Drills {
		if d.Status == content.StatusReady && !d.HasAnswer() {
			t.Errorf("published drill %s is missing an answer", id)
		}
	}
}

func TestDrillAnswerLoadsButStaysPrivate(t *testing.T) {
	const markdown = "Run `ls -la`."
	cat, err := contentfs.Load(fstest.MapFS{
		"drills/vim/a.yaml":  {Data: []byte(drillYAML("drill-a", "vim", "answer: |-\n  "+markdown+"\n"))},
		"dictionary/01.yaml": {Data: []byte(dictYAML)},
	})
	if err != nil {
		t.Fatal(err)
	}
	d := cat.Drills["drill-a"]
	if d.Answer != markdown {
		t.Fatalf("loaded answer = %q, want %q", d.Answer, markdown)
	}
	body, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), markdown) {
		t.Fatalf("drill JSON exposes the answer: %s", body)
	}
}

func TestDrillAnswerCountsAsHelpOnlyWhenGraded(t *testing.T) {
	e := newEnv(t, func(deps *app.Deps) {
		for _, d := range deps.Catalog.Get().Drills {
			d.Answer = "Use `touch " + d.ID + "`."
		}
	})
	v, err := e.svc.StartDrillSet(ctx, e.user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	first := v.Item.ID
	if !v.Item.AnswerAvailable {
		t.Fatal("answer button should be available")
	}
	body, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "Use `touch") {
		t.Fatalf("initial drill view exposes the answer: %s", body)
	}
	if _, err := e.svc.RevealDrillAnswer(ctx, e.newUser(t, "bob"), v.SessionID, first); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("other user's answer request: %v", err)
	}
	execs := len(e.drill.execs)
	for range 2 {
		answer, err := e.svc.RevealDrillAnswer(ctx, e.user, v.SessionID, first)
		if err != nil || answer.ContentID != first || answer.Answer != "Use `touch "+first+"`." {
			t.Fatalf("reveal: %+v, %v", answer, err)
		}
	}
	after, err := e.svc.DrillState(ctx, e.user, v.SessionID)
	if err != nil || after.Position != 0 || after.Item.Attempts != 0 || after.TodaySolved != 0 || len(after.Item.Hints) != 0 {
		t.Fatalf("unexpected state after reveal: %+v, %v", after, err)
	}
	if len(e.drill.execs) != execs {
		t.Fatal("revealing the answer executed a sandbox command")
	}
	progress, err := e.store.Progress(ctx, e.user.ID)
	if err != nil || len(progress) != 0 {
		t.Fatalf("revealing the answer altered progress: %+v, %v", progress, err)
	}

	e.drill.verifyPass = true
	graded, err := e.svc.VerifyDrill(ctx, e.user, v.SessionID, "")
	if err != nil || !graded.Passed || graded.State.TodaySolved != 1 || graded.State.Position != 1 {
		t.Fatalf("grade after reveal: %+v, %v", graded, err)
	}
	progress, err = e.store.Progress(ctx, e.user.ID)
	if p := progress[first]; err != nil || p.Box != srs.MinBox || p.PassCount != 1 {
		t.Fatalf("answer-assisted first pass: %+v, %v", p, err)
	}

	second := graded.State.Item.ID
	if _, err := e.svc.RevealDrillAnswer(ctx, e.user, v.SessionID, first); !errors.Is(err, app.ErrInvalidState) {
		t.Fatalf("reveal for the past question: %v", err)
	}
	graded, err = e.svc.VerifyDrill(ctx, e.user, v.SessionID, "")
	if err != nil || !graded.Passed || graded.State.TodaySolved != 2 {
		t.Fatalf("grade after rejected stale reveal: %+v, %v", graded, err)
	}
	progress, err = e.store.Progress(ctx, e.user.ID)
	if p := progress[second]; err != nil || p.Box != srs.MinBox+1 || p.PassCount != 1 {
		t.Fatalf("unassisted first pass: %+v, %v", p, err)
	}
}

func TestDrillAnswerPreservesHintOrder(t *testing.T) {
	e := newEnv(t, func(deps *app.Deps) {
		for _, d := range deps.Catalog.Get().Drills {
			d.Answer = "Run the command."
		}
	})
	v, err := e.svc.StartDrillSet(ctx, e.user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.RevealDrillAnswer(ctx, e.user, v.SessionID, v.Item.ID); err != nil {
		t.Fatal(err)
	}
	hinted, err := e.svc.DrillHint(ctx, e.user, v.SessionID)
	if err != nil || strings.Join(hinted.Item.Hints, ",") != "h1" {
		t.Fatalf("first hint after answer: %+v, %v", hinted.Item, err)
	}
	if _, err := e.svc.RevealDrillAnswer(ctx, e.user, v.SessionID, v.Item.ID); err != nil {
		t.Fatal(err)
	}
	hinted, err = e.svc.DrillHint(ctx, e.user, v.SessionID)
	if err != nil || strings.Join(hinted.Item.Hints, ",") != "h1,h2" {
		t.Fatalf("second hint after answer: %+v, %v", hinted.Item, err)
	}
}

func TestDrillWithoutAnswer(t *testing.T) {
	e := newEnv(t, nil)
	v, err := e.svc.StartDrillSet(ctx, e.user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if v.Item.AnswerAvailable {
		t.Fatal("a legacy drill without an answer should have no answer button")
	}
	if _, err := e.svc.RevealDrillAnswer(ctx, e.user, v.SessionID, v.Item.ID); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("reveal for a legacy drill without an answer: %v", err)
	}
}
