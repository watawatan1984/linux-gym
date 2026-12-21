//go:build e2e

package e2e_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/labops"
)

func TestPracticeLessonsUseIsolatedTerminal(t *testing.T) {
	srv, svc := setup(t)
	const username, password = "practice-user", "learning-test-password"
	if _, err := svc.CreateUser(context.Background(), username, password); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv.URL)
	c.login(username, password)
	var previous drillView
	c.do("POST", "/api/drills/sets", nil, 201, &previous)
	c.do("POST", "/api/practice/navigation/start", map[string]string{}, 409, nil)
	c.do("POST", "/api/practice/unknown/start", map[string]string{"replace_session_id": previous.SessionID}, 404, nil)
	c.do("GET", "/api/drills/sessions/"+previous.SessionID, nil, 200, nil)

	for _, lesson := range []struct{ id, command, output string }{
		{"navigation", "cd notes && pwd", "\n/workspace/notes\n"},
		{"create", "mkdir -p sample && touch sample/note.txt && test -f sample/note.txt && printf 'created-%s\\n' \"$((20+22))\"", "\ncreated-42\n"},
		{"read", "head -n 1 notes.txt; tail -n 1 notes.txt", "\nmorning\nevening\n"},
		{"copy-move", "cp original.txt copy.txt && mv copy.txt renamed.txt && cat renamed.txt", "\npractice notes\n"},
		{"write-search", "printf 'apple\\nbanana\\napple pie\\n' > fruits.txt; grep apple fruits.txt", "\napple\napple pie\n"},
	} {
		t.Run(lesson.id, func(t *testing.T) {
			c.t = t
			var v drillView
			c.do("POST", "/api/practice/"+lesson.id+"/start", map[string]string{"replace_session_id": previous.SessionID}, 201, &v)
			if v.SessionID == "" || v.SessionID == previous.SessionID || v.Status != "running" {
				t.Fatalf("unexpected practice session: %+v", v)
			}
			var active struct {
				Session struct {
					ID     string `json:"id"`
					Lesson string `json:"practice_lesson"`
				} `json:"session"`
			}
			c.do("GET", "/api/sessions/active", nil, 200, &active)
			if active.Session.ID != v.SessionID || active.Session.Lesson != lesson.id {
				t.Fatalf("unexpected resumable session: %+v", active)
			}
			ws := dialTerminal(t, c, v.SessionID)
			defer ws.CloseNow()
			send(t, ws, lesson.command+"; echo practice-finished-$((20+22))\r")
			out := readUntil(t, ws, "practice-finished-42", 20*time.Second)
			if !strings.Contains(labops.Sanitize([]byte(out)), lesson.output) {
				t.Fatalf("expected output %q, got %q", lesson.output, out)
			}
			previous = v
		})
	}
	c.t = t
	var dashboard struct {
		TodaySolved int `json:"today_solved"`
	}
	c.do("GET", "/api/dashboard", nil, 200, &dashboard)
	if dashboard.TodaySolved != 0 {
		t.Fatalf("practice changed the drill count: %d", dashboard.TodaySolved)
	}
}

func TestDrillAnswerRevealThroughHTTP(t *testing.T) {
	srv, svc := setup(t)
	const password = "learning-test-password"
	for _, username := range []string{"answer-owner", "other-learner"} {
		if _, err := svc.CreateUser(context.Background(), username, password); err != nil {
			t.Fatal(err)
		}
	}
	c := newClient(t, srv.URL)
	c.login("answer-owner", password)
	var v drillView
	c.do("POST", "/api/drills/sets", nil, 201, &v)
	if v.Item == nil {
		t.Fatal("missing first drill")
	}
	p := "/api/drills/sessions/" + v.SessionID
	var state struct {
		Item map[string]any `json:"item"`
	}
	c.do("GET", p, nil, 200, &state)
	if state.Item["answer_available"] != true || state.Item["answer"] != nil || state.Item["verify_script"] != nil {
		t.Fatalf("unexpected initial drill fields: %+v", state.Item)
	}
	request := map[string]string{"content_id": v.Item.ID}
	other := newClient(t, srv.URL)
	other.login("other-learner", password)
	other.do("POST", p+"/answer", request, 404, nil)
	c.do("POST", p+"/answer", map[string]string{"content_id": "drill-file-ops-999"}, 409, nil)
	var answer struct {
		ContentID string `json:"content_id"`
		Answer    string `json:"answer"`
	}
	c.do("POST", p+"/answer", request, 200, &answer)
	const command = "mkdir -p /workspace/app/releases/2026-12"
	if answer.ContentID != v.Item.ID || !strings.Contains(answer.Answer, command) {
		t.Fatalf("unexpected answer: %+v", answer)
	}
	ws := dialTerminal(t, c, v.SessionID)
	defer ws.CloseNow()
	send(t, ws, "test ! -d /workspace/app && echo answer-not-run-$((20+22))\r")
	readUntil(t, ws, "answer-not-run-42", 20*time.Second)
	send(t, ws, command+" && echo answer-run-$((20+22))\r")
	readUntil(t, ws, "answer-run-42", 20*time.Second)
	var result struct {
		Passed bool `json:"passed"`
	}
	c.do("POST", p+"/verify", nil, 200, &result)
	if !result.Passed {
		t.Fatal("applying the learner answer did not pass")
	}
	c.do("POST", p+"/answer", request, 409, nil)
}
