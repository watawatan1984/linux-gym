package unit_test

import (
	"os"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/domain/cmdline"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/infrastructure/contentfs"
)

func TestReflexCards(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents")) // proves accept and reject of every card
	if err != nil {
		t.Fatal(err)
	}
	perLevel, prompts, answers := map[content.Level]int{}, map[string]string{}, map[string]string{}
	for _, c := range cat.Reflex {
		perLevel[c.Level]++
		for i := 0; i < c.Count(); i++ {
			v := c.Variant(i)
			if other, dup := prompts[v.Prompt]; dup {
				t.Errorf("%s and %s ask the same: %s", c.ID, other, v.Prompt)
			}
			a, _ := cmdline.Canonical(v.Accept[0])
			if other, dup := answers[a]; dup && other != c.ID {
				t.Errorf("%s and %s have the same answer: %s", c.ID, other, a)
			}
			prompts[v.Prompt], answers[a] = c.ID, c.ID
			// The words a learner must type as they are appear in the
			// question, so nobody has to guess a file or service name.
			for k, val := range v2vars(c, i) {
				if !strings.Contains(v.Prompt, val) {
					t.Errorf("%s wording %d: the question does not say {%s} = %s", c.ID, i, k, val)
				}
			}
			if n := len([]rune(v.Prompt)); n > 90 {
				t.Errorf("%s: the question is %d characters, too long to read at a glance", c.ID, n)
			}
		}
	}
	for l, want := range map[content.Level]int{content.LevelBeginner: 70, content.LevelIntermediate: 60, content.LevelAdvanced: 40} {
		if perLevel[l] < want {
			t.Errorf("%s has %d cards, want >= %d", l, perLevel[l], want)
		}
	}
}

// TestFirstReflexRoundMixesSubjects: the first round of every class already
// has daily commands of several kinds.
func TestFirstReflexRoundMixesSubjects(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range content.Levels {
		order, subjects := content.ServingOrder(cat.Reflex, l), map[int]bool{}
		for _, c := range order {
			if c.Level != l {
				t.Fatalf("%s: %s is %s", l, c.ID, c.Level)
			}
		}
		for _, c := range order[:8] {
			subjects[c.Subject] = true
		}
		if len(subjects) < 8 {
			t.Errorf("%s: the first round has %d subjects", l, len(subjects))
		}
	}
}

func v2vars(c *content.ReflexCard, i int) map[string]string {
	if len(c.Variants) == 0 {
		return nil
	}
	return c.Variants[i]
}

// TestReflexCardsTakeOtherSpellings checks real cards with the ways people
// really type them, and with near misses.
func TestReflexCardsTakeOtherSpellings(t *testing.T) {
	cat, err := contentfs.Load(os.DirFS("../../contents"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ card, input, want string }{
		{"rx-ls-all", "ls -al", "correct"},
		{"rx-ls-all", "ls -l --all", "correct"},
		{"rx-ls-all", "ls -la .", "correct"},
		{"rx-ls-all", "ls -lt", "wrong_args"},
		{"rx-tar-czf", "tar -czvf logs.tar.gz logs/", "correct"},
		{"rx-tar-czf", "tar -zcf logs.tar.gz logs", "correct"},
		{"rx-tar-xzf", "tar -xvf release.tar.gz", "correct"},
		{"rx-tail-n", "tail -50 app.log", "correct"},
		{"rx-tail-n", "tail -n50 app.log", "correct"},
		{"rx-tail-n", "tail app.log", "wrong_args"},
		{"rx-sc-status", "sudo systemctl status nginx.service", "correct"},
		{"rx-sc-restart", "systemctl restart nginx", "needs_sudo"},
		{"rx-sc-restart", "sudo service nginx restart", "correct"},
		{"rx-jc-follow", "journalctl -fu nginx", "correct"},
		{"rx-jc-follow", "journalctl -f -u nginx", "correct"},
		{"rx-dc-up", "docker-compose up -d", "correct"},
		{"rx-dc-up", "docker compose up --detach", "correct"},
		{"rx-d-ps", "docker container ls", "correct"},
		{"rx-d-exec", "docker exec -ti web bash", "correct"},
		{"rx-d-exec", "docker exec -it db bash", "wrong_args"},
		{"rx-g-commit-m", `git commit -m "Fix login"`, "correct"},
		{"rx-g-commit-m", `git commit -m "Fix logout"`, "wrong_args"},
		{"rx-g-diff-staged", "git diff --cached", "correct"},
		{"rx-grep-r", "grep -r -n proxy_pass /etc/nginx/", "correct"},
		{"rx-grep-r", "grep -rn proxy_pass /etc", "wrong_args"},
		{"rx-ss-ltnp", "sudo ss -tlnp", "correct"},
		{"rx-ss-ltnp", "ss -tlnp", "needs_sudo"},
		{"rx-chmod-644", "chmod 0644 index.html", "correct"},
		{"rx-rm-r", "rm -fr tmp", "correct"},
		{"rx-rm-r", "rm -rf /tmp", "wrong_args"},
		{"rx-my-login", "mysql -uroot -p", "correct"},
		{"rx-my-dump", "mysqldump -uroot -p shop > shop.sql", "correct"},
		{"rx-kill-9", "kill -KILL 1234", "correct"},
		{"rx-kill-9", "kill -s KILL 1234", "correct"},
		{"rx-uniq-count", "sort ips.txt | uniq -c | sort -nr", "correct"},
		{"rx-top-ip", "awk '{print $1}' access.log | sort | uniq -c | sort -nr | head -10", "correct"},
		{"rx-apt-install", "sudo apt-get install -y nginx", "correct"},
		{"rx-df-h", "df -H", "wrong_args"},
		{"rx-scp-up", "scp app.tar.gz deploy@web1:/tmp/", "correct"},
		{"rx-ssh-p", "ssh deploy@web1 -p 2222", "correct"},
		{"rx-ssh-p", "ssh deploy@web1 -P 2222", "wrong_args"},
		{"rx-cp-file", "cp app.conf{,.bak}", "correct"},
		{"rx-tcpdump", "sudo tcpdump -i any port 443", "wrong_args"},
		{"rx-tcpdump", "sudo tcpdump -nni any port 443", "correct"},
		{"rx-rsync-delete-dry", "rsync -n -av --delete dist/ /var/www/html", "correct"},
		{"rx-rsync-delete-dry", "rsync -av --delete dist/ /var/www/html", "wrong_args"},
		{"rx-find-big", "sudo find / -xdev -size +100M -type f", "correct"},
		{"rx-ssh-keygen", "ssh-keygen -t ed25519 -C 'me@pc'", "correct"},
		{"rx-ssh", "ssh ubuntu@203.0.113.10", "correct"},
	} {
		rc, err := cat.ReflexCard(c.card)
		if err != nil {
			t.Errorf("%s: %v", c.card, err)
			continue
		}
		if got := cmdline.Check(c.input, rc.Variant(0).Accept).String(); got != c.want {
			t.Errorf("%s: %q is %s, want %s (answers %q)", c.card, c.input, got, c.want, rc.Variant(0).Accept)
		}
	}
}
