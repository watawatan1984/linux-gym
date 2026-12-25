package unit_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
)

var quoted = regexp.MustCompile(`'[^']*'|"[^"]*"`)

// answerCode returns the command lines of a drill's model answer.
func answerCode(d *content.Drill) string {
	var out []string
	for _, l := range strings.Split(d.Answer, "\n") {
		if strings.HasPrefix(l, "    ") {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return strings.Join(out, "\n")
}

// TestClassesHoldTheRubric checks the shipped drills against the class
// rubric of specs/feature-specs/20261225-drill-classes.md.
func TestClassesHoldTheRubric(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	loop := regexp.MustCompile(`(^|[;\s])(for|while|until)\s`)
	total, core := map[content.Level]int{}, map[content.Level]int{}
	titles, prompts := map[string]string{}, map[string]string{}
	for id, d := range cat.Drills {
		total[d.Level()]++
		if d.Core {
			core[d.Level()]++
		}
		if other, dup := titles[d.Title]; dup {
			t.Errorf("%s and %s have the same title %q", id, other, d.Title)
		}
		if other, dup := prompts[d.Prompt]; dup {
			t.Errorf("%s and %s ask the same", id, other)
		}
		titles[d.Title], prompts[d.Prompt] = id, id
		if d.Level() != content.LevelBeginner {
			continue
		}
		code := answerCode(d)
		bare := strings.ReplaceAll(quoted.ReplaceAllString(code, ""), "||", "")
		for _, l := range strings.Split(bare, "\n") {
			if strings.Count(l, "|") >= 2 {
				t.Errorf("%s is a beginner drill with a pipeline of 3 commands: %s", id, l)
			}
		}
		if loop.MatchString(bare) || strings.Contains(code, "$(") {
			t.Errorf("%s is a beginner drill with a loop or command substitution: %s", id, code)
		}
	}
	for _, c := range []struct {
		level       content.Level
		total, core int
	}{{content.LevelBeginner, 160, 120}, {content.LevelIntermediate, 200, 90}, {content.LevelAdvanced, 90, 40}} {
		if total[c.level] < c.total || core[c.level] < c.core {
			t.Errorf("%s: %d drills, %d everyday ones (want >= %d and >= %d)", c.level, total[c.level], core[c.level], c.total, c.core)
		}
	}
}

// TestEverydayCommandsAreCovered keeps a drill or a reflex card for every
// command a person running a Linux server types daily.
func TestEverydayCommandsAreCovered(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, d := range cat.Drills {
		b.WriteString(answerCode(d) + "\n")
	}
	drills := b.String()
	reflex := map[string]bool{}
	for _, c := range cat.Reflex {
		for i := 0; i < c.Count(); i++ {
			for _, w := range strings.Fields(c.Variant(i).Accept[0]) {
				reflex[w] = true
			}
		}
	}
	for _, cmd := range strings.Fields("ls cp mv rm mkdir ln find tar rsync chmod chown grep sed awk sort uniq cut head tail tee df du ps kill pkill ss curl ssh scp git vim nano diff crontab openssl") {
		if !regexp.MustCompile(`(^|[\s;|&'"(])` + cmd + `(\s|$)`).MatchString(drills) {
			t.Errorf("no drill answers with %s", cmd)
		}
	}
	for _, cmd := range strings.Fields("cd pwd ls cat less tail grep systemctl journalctl docker git ssh scp rsync curl ps kill top free df du apt chmod chown tar crontab mysql mysqldump ss lsof ip") {
		if !reflex[cmd] {
			t.Errorf("no reflex card for %s", cmd)
		}
	}
}

// TestScriptsDoNotCloseThePipeEarly: git log writes commit by commit and
// the echo of bash line by line, so "git log | grep -q" or "| head" ends it with SIGPIPE now and then, and
// under pipefail the drill then fails for no reason the learner can see.
func TestScriptsDoNotCloseThePipeEarly(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	bad := regexp.MustCompile(`\b(git|g)( -C \S+)? (log|reflog|show|diff)\b[^|\n]*\|\s*(grep -[a-zA-Z]*q|head)`)
	echo := regexp.MustCompile(`echo "\$\w+" *\|\s*grep -[a-zA-Z]*q`) // use grep -q ... <<<"$var"
	for id, d := range cat.Drills {
		for _, s := range []string{d.SetupScript, d.VerifyScript, d.SolutionScript, d.WrongScript} {
			if m := bad.FindString(s) + echo.FindString(s); m != "" {
				t.Errorf("%s: %s", id, m)
			}
		}
	}
}
