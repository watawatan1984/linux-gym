//go:build e2e

package e2e_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/labops"
)

func TestCombinedPracticeProducesWorkFiles(t *testing.T) {
	srv, svc := setup(t)
	const username, password = "combined-learner", "learning-test-password"
	if _, err := svc.CreateUser(context.Background(), username, password); err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv.URL)
	c.login(username, password)
	for _, lesson := range []struct {
		id       string
		commands string
		output   []string
	}{
		{
			id: "log-report",
			commands: "ls logs; tail -n 3 logs/daily.log; grep -n ERROR logs/daily.log; " +
				"grep ERROR logs/daily.log | wc -l; grep ERROR logs/daily.log > failures.log; cat failures.log",
			output: []string{"2:08:01 ERROR sales.csv missing", "4:08:05 ERROR stock.csv unreadable", "\n2\n", "\n08:01 ERROR sales.csv missing\n08:05 ERROR stock.csv unreadable\n"},
		},
		{
			id: "collect-files",
			commands: "find incoming -type f -name '*.txt' | sort; grep -l '^status: ready$' incoming/*.txt; " +
				"mkdir -p submission; cp incoming/sales.txt incoming/stock.txt submission/; ls -1 submission; grep -l '^status: ready$' submission/*.txt",
			output: []string{"\nincoming/draft.txt\nincoming/sales.txt\nincoming/stock.txt\n", "\nsubmission/sales.txt\nsubmission/stock.txt\n"},
		},
		{
			id: "csv-count",
			commands: "head -n 1 tickets.csv; tail -n +2 tickets.csv | cut -d ',' -f 2 | sort | uniq -c | sort -nr > report.txt; " +
				"cat report.txt",
			output: []string{"id,category", "3 shipping", "2 account", "1 billing"},
		},
		{
			id: "handoff",
			commands: "ls -1 before after; diff -u before/service.conf after/service.conf; mkdir -p handoff; cp after/service.conf handoff/; " +
				"diff -u before/service.conf after/service.conf > handoff/changes.diff; " +
				"tar --sort=name -czf handoff.tar.gz handoff; tar -tzf handoff.tar.gz; " +
				"tar -xOzf handoff.tar.gz handoff/service.conf | grep '^interval='",
			output: []string{"\n-interval=15\n+interval=30\n", "\nhandoff/\nhandoff/changes.diff\nhandoff/service.conf\n", "\ninterval=30\n"},
		},
	} {
		if !t.Run(lesson.id, func(t *testing.T) {
			c.t = t
			start := "/api/practice/" + lesson.id + "/start"
			var lab drillView
			c.do("POST", start, map[string]string{}, 201, &lab)
			if lab.SessionID == "" || lab.Status != "running" {
				t.Fatalf("lesson did not start: %+v", lab)
			}
			t.Cleanup(func() { c.do("DELETE", "/api/sessions/"+lab.SessionID, nil, 204, nil) })
			ws := dialTerminal(t, c, lab.SessionID)
			defer ws.CloseNow()
			send(t, ws, lesson.commands+"; echo result-check-$((20+22))\r")
			out := labops.Sanitize([]byte(readUntil(t, ws, "result-check-42", 40*time.Second)))
			for _, want := range lesson.output {
				if !strings.Contains(out, want) {
					t.Errorf("expected output %q, got %q", want, out)
				}
			}
			if lesson.id == "csv-count" {
				var reset drillView
				c.do("POST", start, map[string]string{"replace_session_id": lab.SessionID}, 201, &reset)
				if reset.SessionID == lab.SessionID {
					t.Fatal("the reset reused the previous environment")
				}
				lab = reset
				fresh := dialTerminal(t, c, lab.SessionID)
				defer fresh.CloseNow()
				send(t, fresh, "test ! -e report.txt && test -f tickets.csv && echo reset-check-$((20+22))\r")
				readUntil(t, fresh, "reset-check-42", 25*time.Second)
			}
		}) {
			return
		}
	}
}
