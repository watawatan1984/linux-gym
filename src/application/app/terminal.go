package app

import (
	"context"
	"fmt"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

// MaxShellsPerSession bounds concurrent terminals per lab (tabs/reconnects).
const MaxShellsPerSession = 3

// OpenTerminal attaches a learner PTY to the user's session.
func (s *Service) OpenTerminal(ctx context.Context, user ports.User, id string, cols, rows uint16, ip string) (sandbox.Shell, error) {
	return s.OpenTerminalWithGuide(ctx, user, id, cols, rows, ip, nil)
}

// OpenTerminalWithGuide reports command starts and results in a scenario guide.
func (s *Service) OpenTerminalWithGuide(ctx context.Context, user ports.User, id string, cols, rows uint16, ip string, onGuide func(ScenarioGuideResult)) (sandbox.Shell, error) {
	l, err := s.ownedSession(ctx, user.ID, id, "")
	if err != nil {
		return nil, err
	}
	if err := requireRunning(l); err != nil {
		return nil, err
	}
	if s.shells.count(l.ID) >= MaxShellsPerSession {
		return nil, fmt.Errorf("%w: too many open terminals for this session", ErrLimitReached)
	}
	rt, err := s.runtimeFor(l.RuntimeType)
	if err != nil {
		return nil, err
	}
	req := sandbox.ShellRequest{User: sandbox.LearnerUser, WorkDir: workDirFor(l), Cols: cols, Rows: rows}
	if onGuide != nil && l.Mode == session.ModeScenario && l.RuntimeType == string(content.RuntimeIncus) {
		run, err := s.store.ScenarioRun(ctx, l.ID)
		if err != nil {
			return nil, err
		}
		if run.Mode == ScenarioModeGuide {
			report := func(command string, result *sandbox.ExecResult) {
				out, err := s.observeScenarioGuide(ctx, user.ID, l.ID, run.GuideGeneration, command, result)
				if err != nil {
					s.log.Error("record terminal guide progress", "session", l.ID, "err", err)
				} else if out != nil {
					onGuide(*out)
				}
			}
			req.OnCommandStart = func(command string) { report(command, nil) }
			req.OnCommand = func(command string, result sandbox.ExecResult) { report(command, &result) }
		}
	}
	octx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	sh, err := rt.Shell(octx, refOf(l), req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSandboxFailed, err)
	}
	s.touch(ctx, l.ID)
	s.audit(ctx, &user.ID, "terminal.open", l.ID, "success", ip, nil)
	s.metrics.Inc("linuxgym_terminals_opened_total", "mode", string(l.Mode))
	return s.shells.add(l.ID, sh), nil
}

func workDirFor(l session.Session) string {
	if l.Mode == session.ModeScenario {
		return "/home/ubuntu"
	}
	return "/workspace"
}

// Touch is called by the terminal bridge on learner input.
func (s *Service) Touch(ctx context.Context, id string) { s.touch(ctx, id) }
