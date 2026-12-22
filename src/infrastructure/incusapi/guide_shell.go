package incusapi

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

const (
	// Markers distinguish Bash's command boundaries from the typed line and
	// its PTY echo. They are teaching signals, never evidence for grading.
	maxGuideFrame  = 8 << 10
	maxGuideOutput = 64 << 10
)

const guideBashStartup = `
__linuxgym_guide_token=$LINUXGYM_GUIDE_TOKEN
unset LINUXGYM_GUIDE_TOKEN

[[ ! -r /etc/profile ]] || . /etc/profile
for profile in "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile"; do
    if [[ -r "$profile" ]]; then . "$profile"; break; fi
done

# Always retain the just-read command, including repetitions and leading spaces.
HISTCONTROL=
HISTIGNORE=
set -o history
__linuxgym_guide_begin() {
    local line
    line=$(HISTTIMEFORMAT= builtin history 1 | /usr/bin/sed -E '1s/^[[:blank:]]*[0-9]+[[:blank:]]+//') || return
    printf '\033]777;%s;begin;%s\007' "$__linuxgym_guide_token" "$(printf '%s' "$line" | /usr/bin/base64 -w0)"
}
__linuxgym_guide_done() {
    local previous_status=$?
    printf '\033]777;%s;done;%d\007' "$__linuxgym_guide_token" "$previous_status"
    return "$previous_status"
}
PS0='$( __linuxgym_guide_begin )'"$PS0"
PROMPT_COMMAND=(__linuxgym_guide_done "${PROMPT_COMMAND[@]}")
`

func guidedBashCommand() []string {
	return []string{"/bin/bash", "-c", `/bin/bash --rcfile <(printf '%s\n' "$1") -i`, "linuxgym-guide", guideBashStartup}
}

type guideStream struct {
	token     string
	prefix    []byte
	pending   []byte
	command   string
	output    []byte
	truncated bool
	start     func(string)
	observe   func(string, sandbox.ExecResult)
}

func newGuideStream(start func(string), observe func(string, sandbox.ExecResult)) *guideStream {
	token := rand.Text()
	return &guideStream{token: token, prefix: []byte("\x1b]777;" + token + ";"), start: start, observe: observe}
}

// feed removes only this shell's markers and preserves the remaining PTY
// bytes, even when an Incus frame splits a marker or has several commands.
func (g *guideStream) feed(data []byte) []byte {
	g.pending = append(g.pending, data...)
	var output []byte
	for len(g.pending) > 0 {
		start := bytes.Index(g.pending, g.prefix)
		if start < 0 {
			keep := bytes.LastIndexByte(g.pending, '\x1b')
			if keep < 0 || !bytes.HasPrefix(g.prefix, g.pending[keep:]) {
				keep = len(g.pending)
			}
			output = g.forward(output, g.pending[:keep])
			g.pending = g.pending[keep:]
			break
		}
		output = g.forward(output, g.pending[:start])
		g.pending = g.pending[start:]
		end := bytes.IndexByte(g.pending[len(g.prefix):], '\a')
		if end < 0 {
			if len(g.pending) <= maxGuideFrame {
				break
			}
			output = g.forward(output, g.pending[:1])
			g.pending = g.pending[1:]
			continue
		}
		end += len(g.prefix)
		if end > maxGuideFrame || !g.frame(string(g.pending[len(g.prefix):end])) {
			output = g.forward(output, g.pending[:end+1])
		}
		g.pending = g.pending[end+1:]
	}
	if len(g.pending) == 0 {
		g.pending = nil
	}
	return output
}

func (g *guideStream) forward(dst, data []byte) []byte {
	if g.command != "" {
		remaining := maxGuideOutput - len(g.output)
		g.output = append(g.output, data[:min(len(data), remaining)]...)
		g.truncated = g.truncated || len(data) > remaining
	}
	return append(dst, data...)
}

func (g *guideStream) frame(frame string) bool {
	kind, value, _ := strings.Cut(frame, ";")
	switch kind {
	case "begin":
		command, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return false
		}
		g.command = strings.TrimSpace(string(command))
		g.output, g.truncated = nil, false
		if g.command != "" && g.start != nil {
			g.start(g.command)
		}
		return true
	case "done":
		exit, err := strconv.Atoi(value)
		if err != nil || exit < 0 || exit > 255 {
			return false
		}
		if g.command != "" && g.observe != nil {
			g.observe(g.command, sandbox.ExecResult{ExitCode: exit, Output: g.output, Truncated: g.truncated})
		}
		g.command, g.output, g.truncated = "", nil, false
		return true
	default:
		return false
	}
}
