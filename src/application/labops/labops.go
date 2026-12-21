// Package labops contains the trusted operations the app performs inside a
// sandbox: resetting the learner workspace and running content scripts.
// The same code path is used by the web app and by `linuxgym contents:test`,
// so CI exercises exactly what learners get.
package labops

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

// Timeouts for trusted scripts.
const (
	SetupTimeout   = 60 * time.Second
	VerifyTimeout  = 30 * time.Second
	CleanupTimeout = 30 * time.Second
	MaxOutputBytes = 16 * 1024
)

// cleanupScript kills every process except PID 1 (docker-init/systemd),
// the instance's main process and the cleanup script's own ancestry, then
// empties the learner-writable directories. Killing learner shells is
// intentional: the terminal reconnects to a fresh shell for the next item.
const cleanupScript = `#!/usr/bin/env bash
set -euo pipefail
self=$$
keep=" 1 "
p=$self
while [ "$p" -gt 1 ]; do keep="$keep$p "; p=$(awk '{print $4}' /proc/$p/stat); done
main=$(ps -o pid= --ppid 1 --sort=start_time | head -n 1 | tr -d ' ')
[ -n "$main" ] && keep="$keep$main "
# Poll briefly instead of a fixed pause: the next item is usually ready
# within a few milliseconds of the kill (learners wait for this).
for round in $(seq 25); do
  victims=""
  for d in /proc/[0-9]*; do
    pid=${d#/proc/}
    case "$keep" in *" $pid "*) continue;; esac
    victims="$victims $pid"
  done
  [ -z "${victims// }" ] && break
  kill -KILL $victims 2>/dev/null || true
  sleep 0.02
done
find /workspace /tmp /var/tmp -mindepth 1 -delete 2>/dev/null || true
find /workspace -mindepth 1 -print -quit | grep -q . && { echo "workspace not empty after cleanup" >&2; exit 1; }
chown 1000:1000 /workspace && chmod 0755 /workspace
cd /home/ubuntu && find . -mindepth 1 -delete 2>/dev/null || true
exit 0
`

// Result is the outcome of a trusted script.
type Result struct {
	ExitCode  int
	Output    string
	Truncated bool
	TimedOut  bool
	Duration  time.Duration
}

// Passed reports whether the script exited 0.
func (r Result) Passed() bool { return r.ExitCode == 0 && !r.TimedOut }

// ErrScriptFailed wraps a non-zero exit of a script that had to succeed.
var ErrScriptFailed = errors.New("trusted script failed")

// RunScript feeds script to a clean bash via stdin and returns its result.
// Output is sanitised to valid UTF-8 without terminal control sequences so it
// can be shown to the learner and stored safely.
func RunScript(ctx context.Context, rt sandbox.Runtime, ref sandbox.Ref, script string, timeout time.Duration) (Result, error) {
	start := time.Now()
	res, err := rt.Exec(ctx, ref, sandbox.ExecRequest{
		Cmd:       sandbox.ScriptCommand(),
		WorkDir:   "/workspace",
		Stdin:     []byte(script),
		Timeout:   timeout,
		MaxOutput: MaxOutputBytes,
	})
	if err != nil {
		return Result{}, err
	}
	return Result{
		ExitCode:  res.ExitCode,
		Output:    Sanitize(res.Output),
		Truncated: res.Truncated,
		TimedOut:  res.ExitCode == 124 || res.ExitCode == 137,
		Duration:  time.Since(start),
	}, nil
}

// MustRun runs a script that is required to succeed (setup, cleanup).
func MustRun(ctx context.Context, rt sandbox.Runtime, ref sandbox.Ref, name, script string, timeout time.Duration) error {
	r, err := RunScript(ctx, rt, ref, script, timeout)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !r.Passed() {
		return fmt.Errorf("%w: %s exited %d: %s", ErrScriptFailed, name, r.ExitCode, tail(r.Output, 2000))
	}
	return nil
}

// ResetWorkspace kills learner processes and empties the workspace.
func ResetWorkspace(ctx context.Context, rt sandbox.Runtime, ref sandbox.Ref) error {
	return MustRun(ctx, rt, ref, "cleanup", cleanupScript, CleanupTimeout)
}

// Prepare resets the workspace and runs a setup script.
func Prepare(ctx context.Context, rt sandbox.Runtime, ref sandbox.Ref, setup string) error {
	if err := ResetWorkspace(ctx, rt, ref); err != nil {
		return err
	}
	return MustRun(ctx, rt, ref, "setup", setup, SetupTimeout)
}

// Sanitize converts output to valid UTF-8 and strips control characters
// other than newline and tab (ANSI escapes included).
func Sanitize(b []byte) string {
	s := strings.ToValidUTF8(string(b), "\uFFFD")
	var sb strings.Builder
	sb.Grow(len(s))
	inEsc := false
	for _, r := range s {
		switch {
		case inEsc:
			if (r >= '@' && r <= '~') && r != '[' {
				inEsc = false
			}
		case r == 0x1b:
			inEsc = true
		case r == '\n' || r == '\t':
			sb.WriteRune(r)
		case r == '\r':
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0):
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[len(s)-n:]
	for !utf8.ValidString(s) && len(s) > 0 {
		s = s[1:]
	}
	return "…" + s
}
