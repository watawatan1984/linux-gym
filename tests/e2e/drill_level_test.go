//go:build e2e

package e2e_test

import (
	"context"
	"testing"

	"github.com/watawatan1984/linux-gym/src/domain/content"
)

type levelView struct {
	SessionID string `json:"session_id"`
	Level     string `json:"level"`
	Total     int    `json:"total"`
	Position  int    `json:"position"`
	Item      *struct {
		ID         string `json:"id"`
		Difficulty int    `json:"difficulty"`
	} `json:"item"`
}

// TestDrillClassThroughHTTP picks a class like the browser does: every
// question served from the set, in a real container, is of that class.
func TestDrillClassThroughHTTP(t *testing.T) {
	srv, svc := setup(t)
	if _, err := svc.CreateUser(context.Background(), "classy", "correct-horse-battery"); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv.URL)
	c.login("classy", "correct-horse-battery")

	c.do("POST", "/api/drills/sets", map[string]string{"level": "expert"}, 400, nil)
	c.do("POST", "/api/drills/sets", map[string]string{"class": "advanced"}, 400, nil)

	var v levelView
	c.do("POST", "/api/drills/sets", map[string]string{"level": "advanced"}, 201, &v)
	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		if v.Level != "advanced" || v.Total != 10 || v.Item == nil || content.LevelOf(v.Item.Difficulty) != content.LevelAdvanced || seen[v.Item.ID] {
			t.Fatalf("question %d: %+v %+v", i, v, v.Item)
		}
		seen[v.Item.ID] = true
		c.do("POST", "/api/drills/sessions/"+v.SessionID+"/skip", nil, 200, &v)
	}
	c.do("DELETE", "/api/sessions/"+v.SessionID, nil, 204, nil)

	var d struct {
		DrillLevel string `json:"drill_level"`
		Levels     []struct {
			Level string `json:"level"`
			Seen  int    `json:"seen"`
		} `json:"levels"`
	}
	c.do("GET", "/api/dashboard", nil, 200, &d)
	if d.DrillLevel != "advanced" || len(d.Levels) != 3 || d.Levels[2].Seen != 3 || d.Levels[0].Seen != 0 {
		t.Fatalf("dashboard: %+v", d)
	}
	// A client of the version before classes sends no body.
	c.do("POST", "/api/drills/sets", nil, 201, &v)
	if v.Level != "advanced" {
		t.Fatalf("without a class the saved one is used, got %s", v.Level)
	}
	c.do("DELETE", "/api/sessions/"+v.SessionID, nil, 204, nil)
}
