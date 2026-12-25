//go:build e2e

package e2e_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
)

// TestReflexThroughHTTP trains one card until it is a reflex.
func TestReflexThroughHTTP(t *testing.T) {
	srv, svc := setup(t)
	if _, err := svc.CreateUser(context.Background(), "reflex", "correct-horse-battery"); err != nil {
		t.Fatal(err)
	}
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	anon := newClient(t, srv.URL)
	anon.do("GET", "/api/reflex", nil, 401, nil)

	c := newClient(t, srv.URL)
	c.login("reflex", "correct-horse-battery")
	var round struct {
		Level string `json:"level"`
		Cards []struct {
			ID      string `json:"id"`
			Prompts []struct {
				Variant int    `json:"variant"`
				Prompt  string `json:"prompt"`
			} `json:"prompts"`
		} `json:"cards"`
	}
	c.do("POST", "/api/reflex/rounds", map[string]string{"level": "intermediate"}, 200, &round)
	if round.Level != "intermediate" || len(round.Cards) != 8 {
		t.Fatalf("round: %+v", round)
	}
	id, p := round.Cards[0].ID, round.Cards[0].Prompts[0]
	card, err := cat.ReflexCard(id)
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		Correct  bool   `json:"correct"`
		Verdict  string `json:"verdict"`
		Counted  bool   `json:"counted"`
		Answer   string `json:"answer"`
		Streak   int    `json:"streak"`
		Mastered bool   `json:"mastered"`
		Today    int    `json:"today_solved"`
	}
	path := "/api/reflex/cards/" + id
	send := func(input string) (r result) {
		c.do("POST", path+"/attempts", map[string]any{"variant": p.Variant, "input": input, "elapsed_ms": 1500}, 200, &r)
		return r
	}
	answer := card.Variant(p.Variant).Accept[0]
	if r := send("uname -r"); r.Correct || r.Verdict != "wrong_command" || r.Answer != answer {
		t.Fatalf("wrong command: %+v", r)
	}
	if r := send(answer); !r.Correct || r.Counted || r.Today != 0 {
		t.Fatalf("retyped: %+v", r)
	}
	for i := 1; i <= 3; i++ {
		if r := send("  " + answer + " "); r.Streak != i || r.Today != i || r.Mastered != (i == 3) {
			t.Fatalf("answer %d: %+v", i, r)
		}
	}
	var o struct {
		Levels map[string]struct {
			Mastered int `json:"mastered"`
		} `json:"levels"`
	}
	c.do("GET", "/api/reflex", nil, 200, &o)
	if o.Levels["intermediate"].Mastered != 1 {
		t.Fatalf("overview: %+v", o)
	}
	var r result
	c.do("POST", path+"/reveal", map[string]int{"variant": 0}, 200, &r)
	if r.Mastered || r.Answer == "" {
		t.Fatalf("looking at the answer drops the reflex: %+v", r)
	}
	c.do("POST", path+"/attempts", map[string]any{"variant": 99, "input": "ls", "elapsed_ms": 1}, 400, nil)
	c.do("POST", path+"/attempts", map[string]any{"variant": 0, "input": strings.Repeat("a", 100_000), "elapsed_ms": 1}, 400, nil)
	c.do("POST", "/api/reflex/cards/rx-nothing/attempts", map[string]any{"variant": 0, "input": "ls", "elapsed_ms": 1}, 404, nil)
	// A request without the CSRF token is refused.
	c.csrf = ""
	c.do("POST", path+"/attempts", map[string]any{"variant": 0, "input": answer, "elapsed_ms": 1}, 403, nil)
}
