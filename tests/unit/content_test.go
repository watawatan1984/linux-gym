package unit_test

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
)

const okScript = "#!/usr/bin/env bash\nset -euo pipefail\ntrue\n"

func drillYAML(id, cat string, extra string) string {
	return `id: "` + id + `"
category: "` + cat + `"
title: "t"
difficulty: 1
estimated_seconds: 30
related_docs: ["linux-ls"]
prompt: "p"
setup_script: |
  #!/usr/bin/env bash
  set -euo pipefail
  true
verify_script: |
  #!/usr/bin/env bash
  set -euo pipefail
  true
solution_script: |
  #!/usr/bin/env bash
  set -euo pipefail
  true
wrong_script: |
  #!/usr/bin/env bash
  set -euo pipefail
  false
hints: ["h"]
` + extra
}

const dictYAML = `- id: "linux-ls"
  command: "ls"
  category: "linux"
  summary: "s"
  top_options: []
  examples:
    - label: "l"
      code: "ls -la"
`

func TestRealContentsAreValid(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	// 「千本ノック」: at least 300 distinct drills, every category well covered.
	if len(cat.Drills) < 300 || len(cat.Dictionary) < 30 {
		t.Fatalf("catalog too small: %d drills, %d dictionary", len(cat.Drills), len(cat.Dictionary))
	}
	perCat := map[content.DrillCategory]int{}
	for _, d := range cat.Drills {
		perCat[d.Category]++
	}
	for _, c := range content.DrillCategories {
		if perCat[c] < 30 {
			t.Errorf("category %s has only %d drills (want >= 30)", c, perCat[c])
		}
	}
}

func TestLoaderRejectsProblems(t *testing.T) {
	cases := map[string]struct {
		files fstest.MapFS
		want  string
	}{
		"unknown key": {fstest.MapFS{
			"drills/vim/a.yaml":  {Data: []byte(drillYAML("drill-a", "vim", "verfy_script: typo\n"))},
			"dictionary/01.yaml": {Data: []byte(dictYAML)},
		}, "field verfy_script not found"},
		"duplicate id": {fstest.MapFS{
			"drills/vim/a.yaml":  {Data: []byte(drillYAML("drill-a", "vim", ""))},
			"drills/vim/b.yaml":  {Data: []byte(drillYAML("drill-a", "vim", ""))},
			"dictionary/01.yaml": {Data: []byte(dictYAML)},
		}, "duplicate id"},
		"category dir mismatch": {fstest.MapFS{
			"drills/nano/a.yaml": {Data: []byte(drillYAML("drill-a", "vim", ""))},
			"dictionary/01.yaml": {Data: []byte(dictYAML)},
		}, "does not match directory"},
		"dangling related doc": {fstest.MapFS{
			"drills/vim/a.yaml": {Data: []byte(drillYAML("drill-a", "vim", ""))},
		}, "related_docs"},
		"multi document": {fstest.MapFS{
			"drills/vim/a.yaml":  {Data: []byte(drillYAML("drill-a", "vim", "---\nid: x\n"))},
			"dictionary/01.yaml": {Data: []byte(dictYAML)},
		}, "multiple YAML documents"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := contentfs.Load(c.files)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want error containing %q, got %v", c.want, err)
			}
		})
	}
}

func TestDrillValidation(t *testing.T) {
	base := func() content.Drill {
		return content.Drill{ID: "drill-x", Category: content.CatVim, Title: "t", Difficulty: 1, EstimatedSeconds: 30,
			Prompt: "p", SetupScript: okScript, VerifyScript: okScript, SolutionScript: okScript, WrongScript: okScript, Hints: []string{"h"}}
	}
	mutations := map[string]func(*content.Drill){
		"bad id":          func(d *content.Drill) { d.ID = "Drill X" },
		"bad category":    func(d *content.Drill) { d.Category = "emacs" },
		"difficulty":      func(d *content.Drill) { d.Difficulty = 9 },
		"no shebang":      func(d *content.Drill) { d.VerifyScript = "set -euo pipefail\n" },
		"no strict mode":  func(d *content.Drill) { d.SetupScript = "#!/bin/bash\necho hi\n" },
		"no solution":     func(d *content.Drill) { d.SolutionScript = "" },
		"no wrong answer": func(d *content.Drill) { d.WrongScript = "" },
		"no hints":        func(d *content.Drill) { d.Hints = nil },
		"nul byte":        func(d *content.Drill) { d.SetupScript = okScript + "\x00" },
		"huge script":     func(d *content.Drill) { d.SetupScript = okScript + strings.Repeat("x", content.MaxScriptBytes) },
		"estimated range": func(d *content.Drill) { d.EstimatedSeconds = 1 },
	}
	d := base()
	if err := d.Validate(); err != nil {
		t.Fatalf("base drill invalid: %v", err)
	}
	for name, m := range mutations {
		t.Run(name, func(t *testing.T) {
			d := base()
			m(&d)
			if d.Validate() == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	// A draft drill may omit its solution.
	dd := base()
	dd.Status, dd.SolutionScript = content.StatusDraft, ""
	if err := dd.Validate(); err != nil {
		t.Fatalf("draft without solution should be valid: %v", err)
	}
}

func TestScenarioValidation(t *testing.T) {
	s := content.Scenario{ID: "nas-x", Category: content.ScnNAS, Title: "t", Difficulty: 3, Description: "d",
		Objectives: []string{"o"}, Hints: []content.Hint{{Level: 1, Text: "a"}, {Level: 2, Text: "b"}, {Level: 3, Text: "c"}},
		ReviewQuiz:  content.Quiz{Question: "q", Choices: []string{"a", "b"}, CorrectIndex: 1},
		SetupScript: okScript, VerifyScript: okScript, Status: content.StatusDraft}
	s.Runtime.Type, s.Runtime.BaseImage = content.RuntimeIncus, "dojo-ubuntu-2404"
	if err := s.Validate(); err != nil {
		t.Fatalf("valid scenario rejected: %v", err)
	}
	s.Runtime.BlockDevices.Count, s.Runtime.BlockDevices.SizeMB = 2, 200
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "privileged") {
		t.Fatalf("block devices without privileged must be rejected, got %v", err)
	}
	s.Runtime.Privileged = true
	if err := s.Validate(); err != nil {
		t.Fatalf("privileged NAS scenario rejected: %v", err)
	}
	s.Hints = s.Hints[:2]
	if err := s.Validate(); err == nil {
		t.Fatal("missing hint level 3 must be rejected")
	}
	s.Hints = []content.Hint{{Level: 1}, {Level: 2}, {Level: 3}}
	s.ReviewQuiz.CorrectIndex = 5
	if err := s.Validate(); err == nil {
		t.Fatal("quiz index out of range must be rejected")
	}
	if got := (&content.Scenario{Hints: []content.Hint{{Level: 3, Text: "c"}, {Level: 1, Text: "a"}, {Level: 2, Text: "b"}}}).HintsUpTo(2); len(got) != 2 || got[0].Text != "a" || got[1].Text != "b" {
		t.Fatalf("HintsUpTo = %+v", got)
	}
}

// A 1000-knock set is only worth its size if the items are distinct: the
// catalog must reject two drills with the same prompt or the same
// setup+verify pair (copy-paste padding).
func TestCatalogRejectsDuplicateDrills(t *testing.T) {
	mk := func(id, prompt, verify string) *content.Drill {
		return &content.Drill{ID: id, Category: content.CatVim, Title: id, Difficulty: 1, EstimatedSeconds: 30,
			Prompt: prompt, SetupScript: okScript, VerifyScript: okScript + verify, SolutionScript: okScript,
			WrongScript: okScript, Hints: []string{"h"}, Status: content.StatusReady}
	}
	cat := &content.Catalog{Drills: map[string]*content.Drill{
		"drill-a": mk("drill-a", "Do  the thing", "# a\n"),
		"drill-b": mk("drill-b", "do the THING", "# b\n"),
		"drill-c": mk("drill-c", "other", "# c\n"),
		"drill-d": mk("drill-d", "fourth", "# c\n"),
	}}
	errs := cat.CrossCheck()
	var prompt, script bool
	for _, e := range errs {
		if strings.Contains(e.Error(), "same prompt") {
			prompt = true
		}
		if strings.Contains(e.Error(), "same setup and verify") {
			script = true
		}
	}
	if !prompt || !script {
		t.Fatalf("duplicates not detected: %v", errs)
	}
}
