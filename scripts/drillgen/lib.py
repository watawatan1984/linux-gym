import json, os, re, textwrap
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "contents", "drills")
HDR = "#!/usr/bin/env bash\nset -euo pipefail\n"
VERIFY_PRELUDE = 'ok(){ echo "正解！$*"; exit 0; }\nng(){ echo "$*"; exit 1; }\ntrap \'echo "まだ条件を満たしていません（回答ファイルが無いか、形式が違います）。"\' ERR\nW=/workspace\n'
DRILLS = []
# Drills on commands used daily in server work, by number: served first when new.
CORE = {
    "file_ops": {1, 2, 3, 4, 35, 6, 8, 10, 11, 13, 14, 48, 49, 18, 55, 28, 29},
    "nano": {2, 5, 6, 7, 10},
    "perm_user": {1, 2, 3, 37, 6, 7, 10, 11, 45, 25, 30},
    "proc_sys": {1, 2, 3, 36, 5, 6, 7, 39, 40, 15, 16, 17, 48, 49, 22, 26},
    "text_pipe": {1, 2, 3, 4, 5, 7, 9, 12, 18, 19, 20, 40, 41, 44, 45, 48, 52, 53, 54, 55, 66},
    "vim": {1, 34, 6, 8, 9, 11, 13, 14, 18},
}

def _d(s):
    return textwrap.dedent(s).strip("\n") + "\n"

def as_learner(body):
    # run the body as the learner, exactly as a learner would type it
    return HDR + "sudo -u ubuntu -H bash -euo pipefail <<'LEARNER'\ncd /workspace\n" + _d(body) + "LEARNER\n"

def shell_answer(commands, intro="端末で実行します。"):
    return intro + "\n\n" + textwrap.indent(_d(commands), "    ")

def editor_answer(command, steps):
    return shell_answer(command) + "\n" + "\n\n".join(
        f"{index}. {step}" for index, step in enumerate(steps, start=1)
    ) + "\n"

def drill(cat, num, slug, title, diff, secs, docs, prompt, setup, verify, solution, wrong, hints, root_solution=False, chown=True, *, answer=None, core=False):
    if answer is None:
        if root_solution or cat in {"vim", "nano"}:
            raise ValueError(f"{cat}/{num:03d} needs a learner-facing answer")
        answer = shell_answer(solution)
    d = dict(cat=cat, num=num, slug=slug, title=title, diff=diff, secs=secs, docs=docs,
             prompt=_d(prompt),
             setup=HDR + "W=/workspace\n" + ("chown -R ubuntu:ubuntu /workspace\n" if chown else "") + _d(setup) + ("chown -R ubuntu:ubuntu /workspace\n" if chown else ""),
             verify=HDR + VERIFY_PRELUDE + _d(verify),
             solution=(HDR + _d(solution)) if root_solution else as_learner(solution),
             wrong=(HDR + _d(wrong)) if root_solution else as_learner(wrong),
             hints=hints, answer=answer, core=core or num in CORE.get(cat, ()))
    DRILLS.append(d)

def block(s, ind="  "):
    return "|\n" + "".join((ind + l if l.strip() else "") + "\n" for l in s.rstrip("\n").split("\n"))

def write_all():
    seen = set()
    for d in DRILLS:
        cid = d["cat"].replace("_", "-")
        did = f"drill-{cid}-{d['num']:03d}"
        assert did not in seen, did
        seen.add(did)
        path = os.path.join(ROOT, d["cat"], f"{d['num']:03d}-{d['slug']}.yaml")
        assert re.fullmatch(r"[a-z0-9-]+", d["slug"]), d["slug"]
        os.makedirs(os.path.dirname(path), exist_ok=True)
        out = []
        out.append(f'id: {json.dumps(did)}')
        out.append(f'category: {json.dumps(d["cat"])}')
        out.append(f'title: {json.dumps(d["title"], ensure_ascii=False)}')
        out.append(f'difficulty: {d["diff"]}')
        if d["core"]:
            out.append('core: true')
        out.append(f'estimated_seconds: {d["secs"]}')
        out.append('related_docs: ' + json.dumps(d["docs"]))
        out.append('prompt: ' + block(d["prompt"]).rstrip("\n"))
        out.append('answer: ' + block(d["answer"]).rstrip("\n"))
        for k, name in (("setup", "setup_script"), ("verify", "verify_script"), ("solution", "solution_script"), ("wrong", "wrong_script")):
            out.append(f'{name}: ' + block(d[k]).rstrip("\n"))
        out.append('hints:')
        for h in d["hints"]:
            out.append('  - ' + json.dumps(h, ensure_ascii=False))
        with open(path, "w", encoding="utf-8") as f:
            f.write("\n".join(out) + "\n")
    return len(DRILLS)

# ---- helpers for the everyday drills (2026-12-25) ----

def as_ubuntu(body):
    """setup fragment that runs as the learner (files belong to the learner)"""
    return "sudo -u ubuntu -H bash -euo pipefail <<'AS_UBUNTU'\ncd /workspace\n" + _d(body) + "AS_UBUNTU\n"

# A tiny HTTP server on 127.0.0.1:$1 serving directory $2 (the sandbox has no
# network). /old redirects to /new.html, /echo returns method, content type
# and body, /slow answers after 5 seconds, /private wants "Authorization:
# Bearer dojo".
HTTPD = r'''cat > /tmp/httpd.pl <<'PERL'
use IO::Socket::INET; my ($p, $root) = @ARGV; $SIG{CHLD} = 'IGNORE'; $SIG{PIPE} = 'IGNORE';
my $s = IO::Socket::INET->new(LocalAddr => '127.0.0.1', LocalPort => $p, Listen => 16, ReuseAddr => 1) or die $!;
while (my $c = $s->accept) {
  my $l = <$c> // ''; my ($m, $u) = split ' ', $l; $u //= '/'; my %h;
  while (my $x = <$c>) { $x =~ s/\r?\n$//; last if $x eq ''; my ($k, $v) = split /:\s*/, $x, 2; $h{lc $k} = $v }
  my $b = ''; read($c, $b, $h{'content-length'}) if $h{'content-length'};
  my ($st, $ty, $o, $e) = ('200 OK', 'text/plain', '', ''); (my $f = "$root$u") =~ s/\?.*//;
  if ($u eq '/echo') { $o = "$m " . ($h{'content-type'} // '-') . " $b\n" }
  elsif ($u eq '/private') { if (($h{authorization} // '') eq 'Bearer dojo') { $o = "secret-7731\n" } else { $st = '401 Unauthorized'; $o = "token required\n" } }
  elsif ($u eq '/slow') { sleep 5; $o = "slow\n" }
  elsif ($u eq '/old') { $st = '301 Moved Permanently'; $e = "Location: /new.html\r\n"; $o = "moved\n" }
  elsif ($u eq '/broken') { $st = '500 Internal Server Error'; $o = "error\n" }
  elsif (-f $f) { open my $fh, '<', $f; local $/; $o = <$fh>; $ty = 'application/json' if $f =~ /json$/; $ty = 'text/html' if $f =~ /html$/ }
  else { $st = '404 Not Found'; $o = "not found\n" }
  print $c "HTTP/1.1 $st\r\nServer: dojo-web\r\nContent-Type: $ty\r\n${e}Content-Length: " . length($o) . "\r\nConnection: close\r\n\r\n" . ($m eq 'HEAD' ? '' : $o);
  close $c;
}
PERL
chmod 644 /tmp/httpd.pl
httpd(){ setsid sudo -u ubuntu perl /tmp/httpd.pl "$1" "$2" </dev/null >/dev/null 2>&1 & for _ in $(seq 50); do ss -ltn | grep -q ":$1 " && return 0; sleep 0.1; done; echo "httpd did not start" >&2; return 1; }
'''

# An SSH server for the learner's own account on 127.0.0.1:2222, with the
# learner's key already authorised.
SSHD = r'''sudo -u ubuntu -H bash -euo pipefail <<'SSHD_SETUP'
mkdir -p ~/.sshd ~/.ssh ~/remote; chmod 700 ~/.ssh ~/.sshd
ssh-keygen -q -t ed25519 -N '' -f ~/.sshd/host
ssh-keygen -q -t ed25519 -N '' -C learner -f ~/.ssh/id_ed25519
cp ~/.ssh/id_ed25519.pub ~/.ssh/authorized_keys; chmod 600 ~/.ssh/authorized_keys
echo "[127.0.0.1]:2222 $(cut -d' ' -f1,2 ~/.sshd/host.pub)" > ~/.ssh/known_hosts
printf '%s\n' 'Port 2222' 'ListenAddress 127.0.0.1' "HostKey $HOME/.sshd/host" 'UsePAM no' "PidFile $HOME/.sshd/pid" 'PasswordAuthentication no' 'StrictModes no' 'Subsystem sftp internal-sftp' > ~/.sshd/config
setsid /usr/sbin/sshd -f ~/.sshd/config -E ~/.sshd/log </dev/null >/dev/null 2>&1
SSHD_SETUP
for _ in $(seq 50); do ss -ltn | grep -q ":2222 " && break; sleep 0.1; done
'''

def answer_is(expected_cmd, msg, wrong_msg="答えが違います。"):
    """verify fragment: answer.txt must equal the output of expected_cmd"""
    return ('[ -f $W/answer.txt ] || ng "/workspace/answer.txt がありません。"\n'
            f'exp=$({expected_cmd})\ngot=$(sed "s/[[:space:]]*$//" $W/answer.txt)\n'
            f'[ "$got" = "$exp" ] && ok "{msg}"\nng "{wrong_msg}"')

class Series:
    """Numbers drills of one category in order. Append only: the number is
    the drill's id, and learners' results are stored under it."""
    def __init__(self, cat, start):
        self.cat, self.num = cat, start - 1
    def __call__(self, slug, title, diff, secs, prompt, setup, verify, sol, wrong, hint, docs=(), core=True, **kw):
        self.num += 1
        first = _d(sol).strip().split("\n")
        show = first[0] if len(first) == 1 else "`、`".join(first[:3])
        drill(self.cat, self.num, slug, title, diff, secs, list(docs), prompt, setup, verify, sol, wrong,
              [hint, f"`{show}`"], core=core, **kw)
