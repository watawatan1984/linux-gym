package unit_test

import (
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/domain/cmdline"
)

// Lines that mean the same must compare equal, or a learner who is right is
// told to be wrong.
func TestCmdlineAcceptsEquivalentSpellings(t *testing.T) {
	groups := [][]string{
		{"ls -la", "ls -al", "ls -l -a", "ls -a -l", "ls --all -l", "  ls   -la  ", "sudo ls -la", "ls -la;"},
		{"ls -la /var/log", "ls -la /var/log/", "ls /var/log -la"},
		{"cd", "cd ~", "cd $HOME", "cd ~/"},
		{"tail -n 100 app.log", "tail -n100 app.log", "tail -100 app.log", "tail --lines=100 app.log", "tail app.log -n 100", "tail -n 100 ./app.log"},
		{"tail -f -n 50 app.log", "tail -fn 50 app.log", "tail -50f app.log", "tail -fn50 app.log"},
		{"grep -rn 'listen 80' /etc/nginx", `grep -nr "listen 80" /etc/nginx/`, `grep -r -n listen\ 80 /etc/nginx`, "grep --recursive --line-number 'listen 80' /etc/nginx"},
		{"grep -E 'a|b' f", "egrep 'a|b' f"},
		{"cp -r src dst", "cp -R src dst", "cp --recursive src/ dst"},
		{"rm -rf tmp", "rm -fr tmp", "rm -r -f tmp/"},
		{"chmod 644 f", "chmod 0644 f"},
		{"tar czf a.tar.gz data", "tar -czf a.tar.gz data", "tar -c -z -f a.tar.gz data", "tar cvzf a.tar.gz data", "tar -zcf a.tar.gz data/"},
		{"tar xzf a.tar.gz -C /srv", "tar -C /srv -xzf a.tar.gz", "tar -xvzf a.tar.gz -C /srv/"},
		{"ps aux", "ps -aux"}, {"ps -ef", "ps -fe"},
		{"kill -9 1234", "kill -KILL 1234", "kill -SIGKILL 1234", "kill -s KILL 1234", "kill -s 9 1234"},
		{"kill 1234", "kill -15 1234", "kill -TERM 1234"},
		{"find . -name '*.log' -type f", `find -type f -name "*.log"`, `find ./ -type f -name \*.log`},
		{"find /var/log -name '*.gz' -mtime +30 -delete", "find /var/log -mtime +30 -name '*.gz' -delete"},
		{"systemctl status nginx", "systemctl status nginx.service", "systemctl status nginx --no-pager"},
		{"sudo systemctl enable --now nginx", "sudo systemctl enable nginx --now"},
		{"journalctl -u nginx -f", "journalctl -fu nginx", "journalctl -f -u nginx.service", "journalctl --unit=nginx --follow"},
		{`journalctl -u nginx --since "1 hour ago"`, "journalctl --since '1 hour ago' -u nginx", "journalctl --since='1 hour ago' -u nginx"},
		{"docker ps -a", "docker ps --all", "docker container ls -a"},
		{"docker logs -f --tail 100 web", "docker logs --tail=100 --follow web", "docker logs -fn 100 web"},
		{"docker exec -it web bash", "docker exec -ti web bash", "docker exec -i -t web /bin/bash"},
		{"docker compose up -d", "docker-compose up -d", "docker compose up --detach"},
		{"git commit -m 'fix typo'", `git commit -m "fix typo"`, `git commit --message="fix typo"`},
		{"git commit -am 'fix'", "git commit -a -m fix"},
		{"git diff --staged", "git diff --cached"},
		{"git log --oneline -n 5", "git log --oneline -5", "git log -5 --oneline"},
		{"ss -ltnp", "ss -tlnp", "ss -tnlp", "ss --tcp --listening --numeric --processes"},
		{"lsof -i :80", "lsof -i:80", "sudo lsof -i :80"}, {"lsof -i -P -n", "lsof -nP -i"},
		{"ip a", "ip addr", "ip address show", "ip addr show"}, {"ip r", "ip route", "ip route show"},
		{"curl -I http://localhost", "curl --head http://localhost/", "curl -I localhost"},
		{"ssh -p 2222 deploy@web1", "ssh -p2222 deploy@web1"},
		{"ssh web1 'df -h'", "ssh web1 df -h", `ssh web1 "df -h"`},
		{"watch -n 1 'free -h'", "watch -n1 free -h"},
		{"awk '{print $1}' access.log", "awk '{ print $1 }' access.log", "awk '{print  $1}' access.log"},
		{"awk -F: '{print $1}' /etc/passwd", "awk -F ':' '{ print $1 }' /etc/passwd"},
		{"cut -d: -f1 /etc/passwd", "cut -f1 -d ':' /etc/passwd"},
		{"sort -rn", "sort -n -r", "sort -nr"},
		{"sort access | uniq -c | sort -rn | head", "sort access|uniq -c|sort -nr|head"},
		{"./run.sh > out.log 2>&1", "./run.sh >out.log 2>&1", "./run.sh &> out.log"},
		{"echo hi >> f", "echo 'hi' >>f", `echo "hi" >> ./f`},
		{"nohup ./run.sh &", "nohup ./run.sh&"},
		{"sudo apt install nginx", "sudo apt-get install -y nginx", "sudo apt install nginx -y"},
		{"mysql -u root -p shop", "mysql -uroot -p shop", "mysql --user=root -p shop"},
		{"sudo usermod -aG docker alice", "sudo usermod -a -G docker alice"},
		{"sudo -u postgres psql", "sudo --user=postgres psql"},
		{"vim f", "vi f"},
		{"echo $(date)", "echo `date`"},
	}
	for _, g := range groups {
		for _, v := range g[1:] {
			if got := cmdline.Check(v, g[:1]); got != cmdline.Correct {
				a, _ := cmdline.Canonical(g[0])
				b, _ := cmdline.Canonical(v)
				t.Errorf("%q should equal %q: %v\n  %q\n  %q", v, g[0], got, a, b)
			}
		}
	}
}

// Lines that differ in what they do must not be accepted.
func TestCmdlineRejectsDifferentCommands(t *testing.T) {
	cases := []struct {
		in, want string
		v        cmdline.Verdict
	}{
		{"ls -l", "ls -la", cmdline.WrongArgs},
		{"ls -lA", "ls -la", cmdline.WrongArgs},
		{"ll", "ls -la", cmdline.WrongName},
		{"tail -n 10 app.log", "tail -n 100 app.log", cmdline.WrongArgs},
		{"systemctl restart nginx", "sudo systemctl restart nginx", cmdline.NeedsSudo},
		{"systemctl stop nginx", "sudo systemctl restart nginx", cmdline.WrongArgs},
		{"sudo systemctl reload nginx", "sudo systemctl restart nginx", cmdline.WrongArgs},
		{"sudo cd /root", "cd /root", cmdline.WrongArgs},
		{"find . -name *.log", "find . -name '*.log'", cmdline.WrongArgs},
		{"echo '$HOME'", "echo $HOME", cmdline.WrongArgs},
		{"grep 'a|b' f", "grep -E 'a|b' f", cmdline.WrongArgs},
		{"grep -E a|b f", "grep -E 'a|b' f", cmdline.WrongShape},
		{"cp dst src", "cp src dst", cmdline.WrongArgs},
		{"echo hi > f", "echo hi >> f", cmdline.WrongArgs},
		{"./run.sh 2>&1 > out.log", "./run.sh > out.log 2>&1", cmdline.WrongArgs},
		{"nohup ./run.sh", "nohup ./run.sh &", cmdline.WrongShape},
		{"rsync -av src dst", "rsync -av src/ dst", cmdline.WrongArgs},
		{"find . -delete -name '*.log'", "find . -name '*.log' -delete", cmdline.WrongArgs},
		{"docker exec web bash -it", "docker exec -it web bash", cmdline.WrongArgs},
		{"docker logs web", "docker logs -f web", cmdline.WrongArgs},
		{"sort | uniq -c", "sort | uniq -c | sort -rn", cmdline.WrongShape},
		{"git push origin main -f", "git push origin main", cmdline.WrongArgs},
		{"usermod -G docker alice", "sudo usermod -aG docker alice", cmdline.WrongArgs},
		{"kill -9 1234", "kill 1234", cmdline.WrongArgs},
		{"sudo psql", "sudo -u postgres psql", cmdline.WrongArgs},
		{"chmod 0755 f", "chmod 4755 f", cmdline.WrongArgs},
		{"", "ls", cmdline.Unreadable},
		{"echo 'abc", "echo abc", cmdline.Unreadable},
		{strings.Repeat("a", 5000), "ls", cmdline.Unreadable},
		{"awk '{print $2}' f", "awk '{print $1}' f", cmdline.WrongArgs},
		{`awk '{print "a b"}' f`, `awk '{print "ab"}' f`, cmdline.WrongArgs},
	}
	for _, c := range cases {
		if got := cmdline.Check(c.in, []string{c.want}); got != c.v {
			a, _ := cmdline.Canonical(c.in)
			b, _ := cmdline.Canonical(c.want)
			t.Errorf("Check(%q, %q) = %v, want %v\n  %q\n  %q", c.in, c.want, got, c.v, a, b)
		}
	}
}

// Phone keyboards replace quotes and dashes; the learner did not mean that.
func TestCmdlineCleansPhoneInput(t *testing.T) {
	for in, want := range map[string]string{
		"grep ‘listen 80’ f": "grep 'listen 80' f",
		"echo “a b”":         `echo "a b"`,
		"docker ps —all":     "docker ps --all",
		"ls　－la":             "ls -la",
		"ls\x01 -la\x7f":     "ls -la",
	} {
		if got := cmdline.Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func FuzzCmdlineNeverPanics(f *testing.F) {
	for _, s := range []string{"ls -la", "a $(b `c`) 'd", "find . ( -name x )", "docker", "git -C", "sudo", "ps", "kill -", "tar", "ip", "ls -", "ls --", "2>&1", "&&", "x <(y"} {
		f.Add(s, "sudo docker compose up -d")
	}
	f.Fuzz(func(_ *testing.T, a, b string) { cmdline.Check(a, []string{b, a}) })
}
