package app

import (
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/domain/content"
)

func TestExplainScenarioCommand(t *testing.T) {
	dictionary := []content.DictionaryEntry{{
		Command: "example / example2",
		Summary: "教材の辞書にある説明",
		TopOptions: []content.DictionaryOption{
			{Flag: "-q / --quiet", Description: "出力を減らします"},
		},
	}}
	for _, test := range []struct {
		command string
		want    []string
	}{
		{"df -i /var/log", []string{"df", "inode"}},
		{"df --human-readable /var/log", []string{"df", "読みやすい単位"}},
		{"sudo systemctl status --no-pager dojo-api.service", []string{"sudo", "status", "稼働", "--no-pager"}},
		{"systemctl status dojo-api", []string{"status", "q"}},
		{"systemctl is-enabled dojo-backup.timer", []string{"is-enabled", "自動起動"}},
		{"less /var/log/syslog", []string{"less", "q"}},
		{"man systemctl", []string{"man", "q"}},
		{"sleep 20", []string{"sleep", "Ctrl+C"}},
		{"tail -f /var/log/syslog", []string{"tail", "Ctrl+C"}},
		{"find /tmp -type f -mmin +1440 | wc -l", []string{"find", "更新", "|", "wc -l", "行数"}},
		{"printf '%s\n' 'private-value' > /tmp/example", []string{"printf", ">", "上書き"}},
		{"grep key /tmp/log 2>/tmp/error && pwd", []string{"grep", "2>", "エラー出力", "&&", "pwd"}},
		{"grep -Eq 'pipe | with spaces' file || sudo sed -i 's/x/y/' file", []string{"grep", "||", "sed", "直接書き換え"}},
		{"command example2 -q hidden-argument", []string{"教材の辞書にある説明", "出力を減らします"}},
		{"badcommand --password=private-value", []string{"自動で解説できません"}},
	} {
		got := explainScenarioCommand(test.command, dictionary)
		for _, part := range test.want {
			if !strings.Contains(got, part) {
				t.Errorf("%q: explanation %q does not contain %q", test.command, got, part)
			}
		}
		for _, operand := range []string{"private-value", "hidden-argument", "pipe | with spaces"} {
			if strings.Contains(got, operand) {
				t.Errorf("%q: explanation exposes operand %q", test.command, operand)
			}
		}
	}
	if got := explainScenarioCommand("systemctl --no-pager status dojo-api", dictionary); strings.Contains(got, "q ") {
		t.Errorf("disabled pager should not have exit instructions: %q", got)
	}
}

func TestScenarioGuideCommandsHaveExplanations(t *testing.T) {
	for id, steps := range scenarioGuideLessons {
		for i, step := range steps {
			if explanation := explainScenarioCommand(step.Command, nil); strings.TrimSpace(explanation) == "" || strings.Contains(explanation, "自動で解説できません") {
				t.Errorf("%s step %d has no explanation for %q: %s", id, i+1, step.Command, explanation)
			}
			if !matchesScenarioCommand(step.Command, "  "+step.Command+"  ") {
				t.Errorf("%s step %d no longer accepts the listed command", id, i+1)
			}
		}
	}
}

func TestMatchesScenarioCommand(t *testing.T) {
	for _, test := range []struct {
		expected string
		observed string
		want     bool
	}{
		{"df -i /var/log", "df\t -i   /var/log", true},
		{"df -i /var/log", "df /var/log --inodes", true},
		{"df -h /var/log", "df --human-readable /var/log", true},
		{"df -h /var/log", "df -H /var/log", false},
		{"df -i /var/log", "df\n-i /var/log", false},
		{"df -i /var/log", "df -i /var/log; true", false},
		{"df -i /var/log", "df -i /var/log && true", false},
		{"df -i /var/log", "df -i /var/log # comment", false},
		{"df -i /var/log", "df -i /var/log > /tmp/df", false},
		{"grep 'one two' /tmp/log", "grep   'one two' /tmp/log", true},
		{"grep 'one two' /tmp/log", "grep 'one  two' /tmp/log", false},
		{"printf '%s' 2>/tmp/output", "printf '%s' 2 >/tmp/output", false},
		{"find /tmp -name 'a' | wc -l", "find /tmp -name 'a' | wc -l || true", false},
		{"systemctl status dojo-api --no-pager", "systemctl --no-pager status dojo-api.service", true},
		{"systemctl status dojo-api --no-pager", "systemctl status dojo-api", true},
		{"systemctl status dojo-api --no-pager", "systemctl --user status dojo-api", false},
		{"systemctl status dojo-api --no-pager", "systemctl status dojo-api.socket", false},
		{"systemctl status dojo-api --no-pager", "systemctl status dojo-api other.service", false},
		{"systemctl status dojo-api --no-pager", "systemctl status -n 0 dojo-api", false},
		{"systemctl status dojo-api --no-pager", "sudo systemctl status dojo-api", false},
		{"systemctl status dojo-api --no-pager", "systemctl status dojo-api --no-pager; true", false},
		{"sudo systemctl start dojo-api.service", "sudo systemctl start dojo-api", false},
	} {
		if got := matchesScenarioCommand(test.expected, test.observed); got != test.want {
			t.Errorf("matchesScenarioCommand(%q, %q) = %t, want %t", test.expected, test.observed, got, test.want)
		}
	}
}
