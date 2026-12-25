package cmdline

import (
	"slices"
	"sort"
	"strings"
)

// Command is one simple command of a line in canonical form.
type Command struct {
	Sudo bool
	Name string
	text string // everything that is compared, sudo excluded
	// sudoText holds sudo's own options (-u user, -i).
	sudoText string
}

// Line is a parsed command line.
type Line struct {
	Commands []Command
	ops      []string
}

// Parse reads a command line.
func Parse(s string) (Line, error) {
	var l Line
	if len(s) > MaxLen {
		return l, ErrTooLong
	}
	toks, err := lex(strings.TrimSpace(s))
	if err != nil {
		return l, err
	}
	var words, redirs []string
	flush := func() {
		if len(words)+len(redirs) == 0 {
			return
		}
		l.Commands = append(l.Commands, simple(words, redirs))
		words, redirs = nil, nil
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.op == "" {
			words = append(words, t.word)
			continue
		}
		if strings.ContainsAny(t.op, "<>") {
			target := ""
			// 2>&1 is lexed as "2>&" followed by the word 1.
			if i+1 < len(toks) && toks[i+1].op == "" {
				i++
				target = trimPath(toks[i].word)
			}
			redirs = append(redirs, redirect(t.op, target)...)
			continue
		}
		flush()
		l.ops = append(l.ops, t.op)
	}
	flush()
	// A trailing ";" changes nothing.
	for len(l.ops) >= len(l.Commands) && len(l.ops) > 0 && l.ops[len(l.ops)-1] == ";" {
		l.ops = l.ops[:len(l.ops)-1]
	}
	if len(l.Commands) == 0 {
		return l, ErrEmpty
	}
	return l, nil
}

func redirect(op, target string) []string {
	switch op {
	case "&>", ">&":
		if target == "1" || target == "2" {
			return []string{"1>&" + target}
		}
		return []string{"1>" + target, "2>&1"}
	case "&>>":
		return []string{"1>>" + target, "2>&1"}
	case ">", ">>", ">|":
		return []string{"1" + op + target}
	case "<":
		return []string{"0<" + target}
	}
	return []string{op + target}
}

// Canonical returns a comparable form of the line, sudo included.
func Canonical(s string) (string, error) {
	l, err := Parse(s)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for i, c := range l.Commands {
		if i > 0 && i-1 < len(l.ops) {
			b.WriteString(" " + l.ops[i-1] + " ")
		}
		if c.Sudo {
			b.WriteString("sudo " + c.sudoText)
		}
		b.WriteString(c.text)
	}
	if len(l.ops) >= len(l.Commands) {
		b.WriteString(" " + l.ops[len(l.ops)-1]) // a trailing "&"
	}
	return b.String(), nil
}

func simple(words, redirs []string) Command {
	var c Command
	var assigns []string
	for len(words) > 0 && isAssignment(words[0]) {
		assigns = append(assigns, words[0])
		words = words[1:]
	}
	if len(words) > 0 && words[0] == "sudo" {
		flags, rest := parse(specs["sudo"], words[1:])
		c.Sudo = true
		if len(flags) > 0 {
			c.sudoText = strings.Join(flags, " ") + " "
		}
		words = rest
		if len(words) == 0 {
			// "sudo -i" opens a shell: sudo itself is the command.
			return Command{Name: "sudo", text: strings.TrimSpace("sudo " + c.sudoText)}
		}
	}
	c.Name, c.text = command(words)
	if len(assigns) > 0 {
		c.text = strings.Join(assigns, " ") + " " + c.text
	}
	if len(redirs) > 0 {
		c.text += " " + strings.Join(redirs, " ")
	}
	return c
}

func isAssignment(w string) bool {
	i := strings.IndexByte(w, '=')
	if i <= 0 {
		return false
	}
	for j, r := range w[:i] {
		if r != '_' && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (j == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// command canonicalises one command without sudo, redirections and
// assignments. It returns the command name and the comparable text.
func command(words []string) (string, string) {
	if len(words) == 0 {
		return "", ""
	}
	name := words[0]
	for _, dir := range []string{"/usr/bin/", "/bin/", "/usr/sbin/", "/sbin/"} {
		name = strings.TrimPrefix(name, dir)
	}
	args := words[1:]
	if name == "service" && len(args) == 2 {
		name, args = "systemctl", []string{args[1], args[0]}
	}
	if n, ok := names[name]; ok {
		f := strings.Fields(n)
		name, args = f[0], append(append([]string{}, f[1:]...), args...)
	}
	sp, ok := specs[name]
	if !ok {
		return name, join(append([]string{name}, args...))
	}
	// Descend into subcommands: "docker compose up", "git commit".
	key := name
	var prefix []string
	for {
		flags, rest := parse(sp, args)
		if len(rest) == 0 || (name != "docker" && name != "git") {
			break
		}
		sub, ok := specs[key+" "+rest[0]]
		if !ok {
			break
		}
		prefix = append(prefix, flags...)
		prefix = append(prefix, rest[0])
		key, sp, args = key+" "+rest[0], sub, rest[1:]
	}
	if key == "docker container" || key == "docker image" {
		if len(args) > 0 && args[0] == "ls" {
			key = map[string]string{"docker container": "docker ps", "docker image": "docker images"}[key]
			sp, args = specs[key], args[1:]
			prefix = []string{strings.TrimPrefix(key, "docker ")}
		}
	}
	out := append([]string{name}, prefix...)
	switch key {
	case "cd":
		if len(args) == 0 {
			args = []string{"~"}
		}
	case "curl":
		flags, rest := parse(sp, args)
		for i, u := range rest {
			rest[i] = canonURL(u)
		}
		return name, join(append(append(out, flags...), rest...))
	}
	if sp.custom != nil {
		return name, join(append(out, sp.custom(args)...))
	}
	flags, rest := parse(sp, args)
	if name == "ls" && len(rest) == 1 && rest[0] == "." {
		rest = nil
	}
	out = append(out, flags...)
	if name == "awk" && len(rest) > 0 {
		rest[0] = squeezeAwk(rest[0])
	}
	if sp.shell && len(rest) > sp.first {
		line := strings.ReplaceAll(join(rest[sp.first:]), string(lit), "")
		if c, err := Canonical(line); err == nil {
			rest = append(rest[:sp.first:sp.first], "{ "+c+" }")
		}
	}
	if sp.inner && len(rest) > sp.first {
		out = append(out, rest[:sp.first]...)
		_, inner := command(rest[sp.first:])
		return name, join(append(out, inner))
	}
	return name, join(append(out, rest...))
}

func join(parts []string) string { return strings.Join(parts, " ") }

// squeezeAwk drops the blanks of an awk program that mean nothing:
// '{ print $1 }' is '{print $1}'. Text in double quotes is kept.
func squeezeAwk(p string) string {
	r := []rune(strings.ReplaceAll(p, string(lit), ""))
	word := func(c rune) bool {
		return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
	}
	var b strings.Builder
	quoted := false
	last := rune(0)
	for i, c := range r {
		if c == '"' && (i == 0 || r[i-1] != '\\') {
			quoted = !quoted
		}
		if c == ' ' && !quoted {
			if i+1 < len(r) && (r[i+1] == ' ' || !word(last) || !word(r[i+1])) {
				continue
			}
			if i+1 == len(r) {
				continue
			}
		}
		b.WriteRune(c)
		last = c
	}
	return b.String()
}

func canonURL(u string) string {
	if !strings.Contains(u, "://") {
		u = "http://" + u
	}
	return strings.TrimSuffix(u, "/")
}

// trimPath drops spellings of a path that do not change what it names.
func trimPath(w string) string {
	if w == "$HOME" || w == "~/" {
		return "~"
	}
	if strings.HasPrefix(w, "$HOME/") {
		w = "~" + strings.TrimPrefix(w, "$HOME")
	}
	for len(w) > 2 && strings.HasPrefix(w, "./") {
		w = w[2:]
	}
	if len(w) > 1 {
		w = strings.TrimSuffix(w, "/")
	}
	return w
}

// parse splits args into sorted canonical options and operands.
func parse(sp spec, args []string) (flags, rest []string) {
	add := func(name, val string, hasVal bool) {
		if a, ok := sp.alias[name]; ok && a != "" {
			name = a
		}
		if sp.has(sp.ignore, name) || (hasVal && sp.has(sp.ignore, name+"="+val)) {
			return
		}
		f := "-" + name
		if hasVal {
			if sp.unit && name == "u" {
				val = strings.TrimSuffix(val, ".service")
			}
			f += "=" + val
		}
		flags = append(flags, f)
	}
	i := 0
	for ; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			i++
			break
		}
		if strings.HasPrefix(a, "--") {
			name, val, has := strings.Cut(a[2:], "=")
			short, known := sp.long[name]
			if !known {
				short = name
			}
			takes := (known && len(short) == 1 && strings.Contains(sp.vals, short)) || sp.has(sp.longVals, name)
			if !has && takes && i+1 < len(args) {
				i++
				val, has = args[i], true
			}
			add(short, val, has)
			continue
		}
		if len(a) > 1 && a[0] == '-' {
			body := a[1:]
			if sp.count != "" {
				n := len(body) - len(strings.TrimLeft(body, "0123456789"))
				if n > 0 {
					add(sp.count, body[:n], true)
					body = body[n:]
				}
			}
			for body != "" {
				o := body[:1]
				body = body[1:]
				if strings.Contains(sp.vals, o) {
					if body == "" && i+1 < len(args) {
						i++
						body = args[i]
					} else {
						body = strings.TrimPrefix(body, "=")
					}
					add(o, body, true)
					break
				}
				if strings.Contains(sp.maybe, o) {
					if body == "" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
						i++
						body = args[i]
					}
					add(o, body, body != "")
					break
				}
				if strings.Contains(sp.joined, o) && body != "" {
					add(o, body, true)
					break
				}
				add(o, "", false)
			}
			continue
		}
		if sp.stop {
			// ssh also reads options that follow the host.
			if !sp.late || len(rest) > 0 || i+1 >= len(args) || !strings.HasPrefix(args[i+1], "-") {
				break
			}
		}
		rest = append(rest, a)
	}
	rest = append(rest, args[min(i, len(args)):]...)
	for j := range rest {
		if !sp.slash {
			rest[j] = trimPath(rest[j])
		}
		if sp.unit {
			rest[j] = strings.TrimSuffix(rest[j], ".service")
		}
	}
	sort.Strings(flags)
	return slices.Compact(flags), rest // -nn is -n
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func raw(args []string) []string { return args }

func rawSorted(args []string) []string {
	out := append([]string{}, args...)
	sort.Strings(out)
	return out
}

func sortLetters(s string) string {
	r := strings.Split(s, "")
	sort.Strings(r)
	return strings.Join(r, "")
}

// psArgs keeps BSD (ps aux) and Unix (ps -ef) options apart.
func psArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i, a := range args {
		switch {
		case i == 0 && (a == "-aux" || (len(a) == 3 && sortLetters(a) == "aux")):
			out = append(out, "aux")
		case strings.HasPrefix(a, "--"):
			out = append(out, a)
		case i == 0 && len(a) > 1 && a[0] == '-' && !strings.ContainsAny(a, "opuC"):
			out = append(out, "-"+sortLetters(a[1:]))
		default:
			out = append(out, a)
		}
	}
	return out
}

var signals = map[string]string{"1": "HUP", "2": "INT", "3": "QUIT", "9": "KILL", "15": "TERM", "18": "CONT", "19": "STOP", "10": "USR1", "12": "USR2"}

func signal(s string) string {
	s = strings.TrimPrefix(strings.ToUpper(s), "SIG")
	if n, ok := signals[s]; ok {
		return n
	}
	return s
}

// killArgs reads the signal of kill, pkill and killall.
func killArgs(args []string) []string {
	sig := "TERM"
	var opts, rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case (a == "-s" || a == "--signal") && i+1 < len(args):
			i++
			sig = signal(args[i])
		case strings.HasPrefix(a, "--signal="):
			sig = signal(strings.TrimPrefix(a, "--signal="))
		case a == "-u" && i+1 < len(args):
			i++
			opts = append(opts, "-u="+args[i])
		case a == "-f" || a == "-x" || a == "-l" || a == "-0":
			opts = append(opts, a)
		case len(a) > 1 && a[0] == '-' && len(rest) == 0:
			sig = signal(a[1:])
		default:
			rest = append(rest, a)
		}
	}
	sort.Strings(opts)
	return append(append([]string{sig}, opts...), rest...)
}

func chmodArgs(args []string) []string {
	var flags, rest []string
	for _, a := range args {
		switch {
		case a == "-R" || a == "--recursive":
			flags = append(flags, "-R")
		case a == "-v" || a == "--verbose":
		default:
			rest = append(rest, trimPath(a))
		}
	}
	if len(rest) > 0 {
		if m := rest[0]; len(m) == 4 && m[0] == '0' && allDigits(m) {
			rest[0] = m[1:]
		}
	}
	return append(flags, rest...)
}

func chownArgs(args []string) []string {
	flags, rest := parse(spec{ignore: "v verbose", long: m("recursive", "R", "no-dereference", "h")}, args)
	return append(flags, rest...)
}

// tarArgs accepts the old bundled style (tar xzf A) and the dashed one.
func tarArgs(args []string) []string {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		args = append([]string{"-" + args[0]}, args[1:]...)
	}
	flags, rest := parse(spec{vals: "fCTX", ignore: "v", long: m("create", "c", "extract", "x", "list", "t", "gzip", "z", "bzip2", "j", "xz", "J", "file", "f", "directory", "C", "verbose", "v", "preserve-permissions", "p"),
		alias: m("get", "x"), longVals: "exclude strip-components"}, args)
	for i, f := range flags {
		if strings.HasPrefix(f, "-C=") || strings.HasPrefix(f, "-f=") {
			flags[i] = f[:3] + trimPath(f[3:])
		}
	}
	return append(flags, rest...)
}

var ipObjects = map[string]string{"a": "addr", "ad": "addr", "add": "addr", "address": "addr", "r": "route", "ro": "route", "l": "link", "li": "link", "n": "neigh", "nei": "neigh", "neighbour": "neigh"}

// ipArgs reads abbreviated objects (ip a = ip addr = ip addr show).
func ipArgs(args []string) []string {
	var flags, rest []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			if a == "-c" || strings.HasPrefix(a, "-color") {
				continue
			}
			flags = append(flags, a)
			continue
		}
		rest = append(rest, a)
	}
	if len(rest) > 0 {
		if o, ok := ipObjects[rest[0]]; ok {
			rest[0] = o
		}
		if len(rest) > 1 && (rest[1] == "show" || rest[1] == "s" || rest[1] == "sh" || rest[1] == "list" || rest[1] == "ls") {
			rest = append(rest[:1], rest[2:]...)
		}
		if len(rest) > 1 && rest[1] == "dev" && rest[0] != "route" {
			rest = append(rest[:1], rest[2:]...)
		}
	}
	sort.Strings(flags)
	return append(flags, rest...)
}

// findArity is the number of values a find test takes.
var findArity = map[string]int{"-name": 1, "-iname": 1, "-path": 1, "-type": 1, "-size": 1, "-mtime": 1, "-mmin": 1, "-user": 1, "-group": 1, "-perm": 1, "-newer": 1,
	"-maxdepth": 1, "-mindepth": 1, "-atime": 1, "-ctime": 1, "-empty": 0, "-xdev": 0, "-nouser": 0, "-xtype": 1, "-inum": 1, "-links": 1, "-samefile": 1}

// findArgs sorts the tests of a plain "and" expression. With -o, ! or
// parentheses, or a test after an action, the order matters and is kept.
func findArgs(args []string) []string {
	var paths []string
	i := 0
	for ; i < len(args) && !strings.HasPrefix(args[i], "-") && args[i] != "!" && !strings.HasPrefix(args[i], string(lit)+"("); i++ {
		p := trimPath(args[i])
		if p == "./" {
			p = "."
		}
		paths = append(paths, p)
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var tests []string
	j := i
	for j < len(args) {
		n, ok := findArity[args[j]]
		if !ok || j+n >= len(args) {
			break
		}
		val := args[j : j+n+1]
		if args[j] == "-perm" && len(val) == 2 && len(val[1]) == 4 && val[1][0] == '0' && allDigits(val[1]) {
			val = []string{"-perm", val[1][1:]}
		}
		tests = append(tests, strings.Join(val, "="))
		j += n + 1
	}
	tail := append([]string{}, args[j:]...)
	for _, t := range tail {
		if _, isTest := findArity[t]; isTest || t == "-o" || t == "-or" || t == "!" || t == "-not" {
			return append(paths, args[i:]...)
		}
	}
	if n := len(tail); n == 1 && tail[0] == "-print" {
		tail = nil
	}
	sort.Strings(tests)
	return append(append(paths, tests...), tail...)
}

// Verdict is the outcome of comparing a typed line with a card's answers.
type Verdict int

// Verdicts, from right to furthest from right.
const (
	Correct    Verdict = iota
	NeedsSudo          // right, but the answer needs sudo
	WrongArgs          // the right command, wrong options or operands
	WrongShape         // starts right, but the pipeline differs
	WrongName          // another command
	Unreadable         // empty, too long, or an unclosed quote
)

// String names a verdict for the API.
func (v Verdict) String() string {
	return [...]string{"correct", "needs_sudo", "wrong_args", "wrong_shape", "wrong_command", "unreadable"}[v]
}

// Check compares a typed line with every accepted answer and returns the
// best verdict. A sudo the answers do not ask for is accepted, because it
// runs the same command; a missing sudo is not.
func Check(input string, accept []string) Verdict {
	in, err := Parse(Clean(input))
	if err != nil {
		return Unreadable
	}
	best := WrongName
	for _, a := range accept {
		want, err := Parse(a)
		if err != nil {
			continue
		}
		if v := compare(in, want); v < best {
			best = v
		}
	}
	return best
}

func compare(in, want Line) Verdict {
	if len(in.Commands) != len(want.Commands) || strings.Join(in.ops, " ") != strings.Join(want.ops, " ") {
		if in.Commands[0].Name == want.Commands[0].Name {
			return WrongShape
		}
		return WrongName
	}
	same, sudo := true, false
	for i, c := range in.Commands {
		w := want.Commands[i]
		switch {
		case w.Sudo && !c.Sudo:
			sudo = true
			same = same && c.text == w.text
		case c.Sudo && !w.Sudo:
			same = same && c.text == w.text && c.sudoText == "" && !builtins[c.Name]
		default:
			same = same && c.text == w.text && c.sudoText == w.sudoText
		}
	}
	switch {
	case same && !sudo:
		return Correct
	case same:
		return NeedsSudo
	case in.Commands[0].Name == want.Commands[0].Name:
		return WrongArgs
	}
	return WrongName
}

// Known reports whether every command of the line has a spec, so that
// spelling variants of it are understood. Card validation requires it.
func Known(s string) (bool, string) {
	l, err := Parse(s)
	if err != nil {
		return false, err.Error()
	}
	for _, c := range l.Commands {
		if _, ok := specs[c.Name]; !ok && !strings.HasPrefix(c.Name, "./") {
			return false, c.Name
		}
	}
	return true, ""
}
