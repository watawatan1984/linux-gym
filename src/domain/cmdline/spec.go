package cmdline

import "strings"

// spec tells how one command (or subcommand) reads its arguments. Only
// commands with a spec are normalised; every other command is compared word
// by word, which is strict but never accepts a wrong answer.
type spec struct {
	// vals are the short options that take a value (-n 5 or -n5).
	vals string
	// maybe are the short options with an optional value: the next word is
	// taken only when it cannot be another option (lsof -i :80).
	maybe string
	// joined are the short options whose value may only be attached (-pX).
	joined string
	// long maps a long option to its short form ("all": "a"). A long option
	// that is not listed keeps its own name.
	long map[string]string
	// longVals are the long options (without a short form) taking a value.
	longVals string
	// alias maps a short option to an equivalent one ("R": "r").
	alias map[string]string
	// ignore lists options that change only the amount of output, so an
	// answer with or without them is the same ("v", "no-pager").
	ignore string
	// count is the option that -NUM stands for (head -5 = head -n 5).
	count string
	// stop ends option parsing at the first operand: the rest belongs to
	// another command (ssh host CMD, docker exec NAME CMD).
	stop bool
	// late reads options after the first operand too, although stop is set.
	late bool
	// slash keeps a trailing slash, which means something (rsync).
	slash bool
	// unit drops the ".service" suffix of operands.
	unit bool
	// inner is set when the operands after the options are a command line
	// of their own (sudo, xargs, nohup, time, watch).
	inner bool
	// first is the number of operands before the inner command (docker exec
	// NAME CMD: 1).
	first int
	// shell is set when the operands after first are joined into one shell
	// line, so quoting them as a whole changes nothing (ssh, watch).
	shell bool
	// custom replaces the generic parser.
	custom func(args []string) []string
}

func (s spec) has(list, name string) bool {
	for _, f := range strings.Fields(list) {
		if f == name {
			return true
		}
	}
	return false
}

func m(pairs ...string) map[string]string {
	out := map[string]string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		out[pairs[i]] = pairs[i+1]
	}
	return out
}

// names maps a command to the name it is compared under.
var names = map[string]string{
	"apt-get": "apt", "egrep": "grep -E", "fgrep": "grep -F", "docker-compose": "docker compose",
	"vi": "vim", "[": "test", ".": "source",
}

// specs is keyed by command, or "command subcommand [subcommand]".
var specs = map[string]spec{
	"ls": {vals: "I", long: m("all", "a", "almost-all", "A", "human-readable", "h", "reverse", "r", "recursive", "R", "inode", "i", "directory", "d")},
	"cd": {}, "pwd": {}, "whoami": {}, "clear": {}, "exit": {}, "history": {}, "uptime": {}, "hostname": {}, "true": {},
	"reboot": {}, "nproc": {}, "lsblk": {vals: "o", long: m("fs", "f", "output", "o")}, "blkid": {}, "lscpu": {}, "groups": {}, "w": {}, "who": {}, "last": {vals: "n", count: "n"},
	"jobs": {}, "fg": {}, "bg": {}, "wait": {}, "export": {}, "alias": {}, "source": {}, "which": {}, "type": {}, "man": {vals: "k"}, "date": {vals: "d", long: m("date", "d", "utc", "u")},
	"id": {long: m("user", "u", "group", "g", "groups", "G", "name", "n")}, "uname": {long: m("all", "a", "kernel-release", "r")},
	"cat": {long: m("number", "n")}, "tac": {}, "less": {}, "file": {}, "stat": {vals: "c", long: m("format", "c")}, "tree": {vals: "L"}, "touch": {vals: "dr"},
	"cp":    {vals: "t", ignore: "v", alias: m("R", "r"), long: m("recursive", "r", "archive", "a", "interactive", "i", "no-clobber", "n", "force", "f", "update", "u", "verbose", "v")},
	"mv":    {vals: "t", ignore: "v", long: m("interactive", "i", "no-clobber", "n", "force", "f", "verbose", "v")},
	"rm":    {ignore: "v", alias: m("R", "r"), long: m("recursive", "r", "force", "f", "interactive", "i", "verbose", "v")},
	"mkdir": {vals: "m", ignore: "v", long: m("parents", "p", "mode", "m", "verbose", "v")}, "rmdir": {ignore: "v", long: m("parents", "p")},
	"ln": {ignore: "v", alias: m("T", "n"), long: m("symbolic", "s", "force", "f", "no-dereference", "n")}, "readlink": {}, "realpath": {},
	"head": {vals: "nc", count: "n", long: m("lines", "n", "bytes", "c")},
	"tail": {vals: "nc", count: "n", long: m("lines", "n", "bytes", "c", "follow", "f")},
	"grep": {vals: "ABCefm", count: "C", ignore: "color=auto", long: m("ignore-case", "i", "recursive", "r", "line-number", "n", "invert-match", "v", "count", "c",
		"files-with-matches", "l", "word-regexp", "w", "extended-regexp", "E", "fixed-strings", "F", "only-matching", "o", "quiet", "q", "after-context", "A",
		"before-context", "B", "context", "C", "regexp", "e", "with-filename", "H", "no-filename", "h", "max-count", "m"), longVals: "include exclude exclude-dir"},
	"wc":   {long: m("lines", "l", "words", "w", "bytes", "c", "chars", "m")},
	"sort": {vals: "ktoS", long: m("numeric-sort", "n", "reverse", "r", "unique", "u", "human-numeric-sort", "h", "key", "k", "field-separator", "t", "version-sort", "V", "output", "o")},
	"uniq": {long: m("count", "c", "repeated", "d", "unique", "u")},
	"cut":  {vals: "dfc", long: m("delimiter", "d", "fields", "f", "characters", "c")},
	"tr":   {long: m("delete", "d", "squeeze-repeats", "s")}, "tee": {long: m("append", "a")}, "diff": {long: m("unified", "u", "recursive", "r", "brief", "q")},
	"sed": {vals: "e", joined: "i", long: m("quiet", "n", "silent", "n", "regexp-extended", "E", "in-place", "i", "expression", "e"), alias: m("r", "E")},
	"awk": {vals: "Fv", long: m("field-separator", "F")}, "jq": {long: m("raw-output", "r", "compact-output", "c")}, "echo": {}, "printf": {}, "column": {vals: "s"}, "paste": {vals: "d"}, "comm": {}, "xxd": {}, "nl": {},
	"df": {long: m("human-readable", "h", "inodes", "i", "print-type", "T")}, "du": {vals: "d", long: m("human-readable", "h", "summarize", "s", "max-depth", "d", "all", "a", "total", "c", "one-file-system", "x")},
	"free": {vals: "s", long: m("human", "h", "mega", "m")}, "top": {vals: "pubnd"}, "htop": {}, "vmstat": {}, "iostat": {}, "dmesg": {long: m("ctime", "T", "follow", "w", "human", "H", "level", "l"), vals: "l"},
	"ps":   {custom: psArgs},
	"kill": {custom: killArgs}, "pkill": {custom: killArgs}, "killall": {custom: killArgs}, "pgrep": {vals: "uP", long: m("full", "f", "list-name", "l", "list-full", "a", "exact", "x")},
	"nice": {vals: "n", stop: true, inner: true, count: "n"}, "renice": {vals: "npu"}, "nohup": {stop: true, inner: true}, "time": {stop: true, inner: true}, "timeout": {vals: "ks", stop: true, inner: true, first: 1},
	"watch": {vals: "n", stop: true, shell: true, long: m("interval", "n", "differences", "d")}, "strace": {vals: "peos"}, "lsof": {vals: "upac", maybe: "i"},
	"ss":    {long: m("listening", "l", "tcp", "t", "udp", "u", "numeric", "n", "processes", "p", "all", "a", "summary", "s")},
	"chmod": {custom: chmodArgs}, "chown": {custom: chownArgs}, "chgrp": {ignore: "v", long: m("recursive", "R")}, "umask": {}, "getfacl": {}, "setfacl": {vals: "mx"},
	"useradd": {vals: "sGgdu", long: m("create-home", "m", "shell", "s", "groups", "G")}, "usermod": {vals: "sGgdlL", long: m("append", "a", "groups", "G", "shell", "s")},
	"userdel": {long: m("remove", "r")}, "passwd": {long: m("lock", "l", "unlock", "u")}, "groupadd": {}, "gpasswd": {vals: "ad"}, "adduser": {}, "visudo": {}, "su": {alias: m("l", "")}, "chage": {vals: "MEd"},
	"tar": {custom: tarArgs}, "gzip": {long: m("decompress", "d", "keep", "k")}, "gunzip": {long: m("keep", "k")}, "zcat": {}, "zgrep": {}, "zip": {}, "unzip": {vals: "d"},
	"rsync":   {vals: "e", slash: true, ignore: "progress P h", long: m("archive", "a", "compress", "z", "dry-run", "n", "verbose", "v", "rsh", "e", "human-readable", "h"), longVals: "exclude include bwlimit"},
	"ssh":     {vals: "piLRDJloF", stop: true, late: true, shell: true, first: 1},
	"scp":     {vals: "PioF"},
	"sftp":    {vals: "Pi"},
	"ping":    {vals: "ciW"},
	"curl":    {vals: "oXHduwbcAemF", long: m("head", "I", "silent", "s", "show-error", "S", "output", "o", "location", "L", "remote-name", "O", "include", "i", "request", "X", "header", "H", "data", "d", "user", "u", "write-out", "w", "insecure", "k", "fail", "f", "verbose", "v", "max-time", "m"), longVals: "resolve connect-timeout retry"},
	"wget":    {vals: "OP"},
	"dig":     {custom: rawSorted},
	"host":    {},
	"nc":      {vals: "w"},
	"ip":      {custom: ipArgs},
	"crontab": {vals: "u"}, "at": {}, "ssh-keygen": {vals: "tfCblRN", ignore: "C"}, "ssh-copy-id": {vals: "ip"}, "ssh-add": {}, "ssh-agent": {},
	"openssl": {custom: raw}, "tcpdump": {vals: "icwr"}, "nginx": {vals: "s"}, "apachectl": {}, "certbot": {},
	"vim": {}, "nano": {}, "sudoedit": {}, "dpkg": {}, "snap": {}, "mount": {vals: "to"}, "umount": {}, "mkswap": {}, "swapon": {}, "swapoff": {}, "mdadm": {}, "fdisk": {}, "mkfs.ext4": {}, "dd": {custom: rawSorted},
	"find": {custom: findArgs}, "xargs": {vals: "InPL", stop: true, inner: true, long: m("null", "0", "no-run-if-empty", "r")},
	"sudo": {vals: "ug", inner: true, stop: true, long: m("user", "u", "login", "i")},
	"apt":  {ignore: "y yes q"}, "shutdown": {}, "logrotate": {}, "ufw": {}, "sysctl": {}, "test": {}, "lsusb": {}, "fuser": {}, "md5sum": {}, "sha256sum": {long: m("check", "c")}, "env": {}, "printenv": {}, "tmux": {vals: "stn"}, "screen": {vals: "Sr"},
	"mysql":     {vals: "uhPDe", joined: "p", long: m("user", "u", "password", "p", "host", "h", "port", "P", "execute", "e")},
	"mysqldump": {vals: "uhP", joined: "p", long: m("user", "u", "password", "p", "host", "h")},
	"psql":      {vals: "Uhpdc"}, "redis-cli": {vals: "hpa"},
	"systemctl": {ignore: "no-pager l full", unit: true, vals: "t", long: m("type", "t"), longVals: "state"}, "service": {},
	"systemd-analyze": {}, "timedatectl": {}, "hostnamectl": {}, "loginctl": {},
	"journalctl":    {ignore: "no-pager", unit: true, vals: "unptgSU", long: m("unit", "u", "follow", "f", "lines", "n", "priority", "p", "boot", "b", "reverse", "r", "dmesg", "k", "since", "S", "until", "U", "catalog", "x", "pager-end", "e"), longVals: "vacuum-size vacuum-time", joined: "b"},
	"docker":        {stop: true, vals: "H"},
	"docker ps":     {long: m("all", "a", "quiet", "q", "filter", "f"), vals: "f", longVals: "format"},
	"docker images": {long: m("all", "a", "quiet", "q")},
	"docker logs":   {vals: "n", long: m("follow", "f", "tail", "n", "timestamps", "t"), longVals: "since"},
	"docker exec":   {vals: "uwe", stop: true, inner: true, first: 1, long: m("interactive", "i", "tty", "t", "user", "u", "workdir", "w", "env", "e")},
	"docker run":    {vals: "pveuw", stop: true, inner: true, first: 1, long: m("detach", "d", "interactive", "i", "tty", "t", "publish", "p", "volume", "v", "env", "e"), longVals: "name network restart"},
	"docker build":  {vals: "tf", long: m("tag", "t", "file", "f")},
	"docker stop":   {vals: "t"}, "docker start": {}, "docker restart": {}, "docker pull": {}, "docker push": {}, "docker tag": {}, "docker login": {}, "docker kill": {},
	"docker rm": {long: m("force", "f", "volumes", "v")}, "docker rmi": {long: m("force", "f")}, "docker cp": {}, "docker stats": {}, "docker top": {}, "docker port": {},
	"docker inspect": {vals: "f", long: m("format", "f")},
	"docker system":  {long: m("all", "a", "force", "f")}, "docker volume": {}, "docker network": {}, "docker image": {long: m("all", "a", "force", "f")}, "docker container": {long: m("force", "f")}, "docker builder": {long: m("all", "a", "force", "f")},
	"docker compose":    {vals: "fp", stop: true, long: m("file", "f", "project-name", "p")},
	"docker compose up": {long: m("detach", "d")}, "docker compose down": {long: m("volumes", "v")}, "docker compose ps": {long: m("all", "a")},
	"docker compose logs": {long: m("follow", "f", "tail", "n"), vals: "n"}, "docker compose restart": {}, "docker compose stop": {}, "docker compose start": {}, "docker compose pull": {}, "docker compose config": {},
	"docker compose exec": {vals: "uwe", stop: true, inner: true, first: 1, ignore: "i t it"}, "docker compose run": {vals: "uwe", stop: true, inner: true, first: 1, ignore: "i t"}, "docker compose build": {},
	"git":        {vals: "Cc", stop: true},
	"git status": {long: m("short", "s", "branch", "b")}, "git add": {long: m("all", "A", "patch", "p")},
	"git commit": {vals: "mF", long: m("message", "m", "all", "a")}, "git push": {long: m("set-upstream", "u", "force", "f", "delete", "d")}, "git pull": {}, "git fetch": {long: m("prune", "p", "all", "all")},
	"git log":  {vals: "nSLG", count: "n", long: m("max-count", "n", "patch", "p"), longVals: "author since format pretty"},
	"git diff": {long: m("cached", "staged")}, "git show": {}, "git branch": {long: m("all", "a", "delete", "d", "move", "m", "remotes", "r", "verbose", "v")},
	"git switch": {long: m("create", "c")}, "git checkout": {}, "git merge": {}, "git rebase": {long: m("interactive", "i")}, "git restore": {vals: "s", long: m("staged", "S", "source", "s")},
	"git reset": {}, "git revert": {}, "git stash": {vals: "m", long: m("include-untracked", "u", "message", "m")}, "git clone": {vals: "b", long: m("branch", "b"), longVals: "depth"}, "git init": {}, "git tag": {vals: "m", long: m("annotate", "a", "message", "m", "delete", "d")},
	"git remote": {long: m("verbose", "v")}, "git cherry-pick": {}, "git blame": {vals: "L"}, "git reflog": {}, "git bisect": {}, "git config": {}, "git rm": {}, "git clean": {}, "git worktree": {}, "git grep": {long: m("line-number", "n")},
}

// builtins cannot be run through sudo.
var builtins = map[string]bool{"cd": true, "export": true, "alias": true, "history": true, "source": true, "exit": true, "jobs": true, "fg": true, "bg": true, "umask": true, "wait": true, "type": true}
