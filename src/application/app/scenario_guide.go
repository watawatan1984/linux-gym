package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/ports"
	"github.com/watawatan1984/linux-gym/src/domain/content"
	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/domain/session"
)

const (
	ScenarioModeNormal = "normal"
	ScenarioModeGuide  = "guide"

	scenarioGuideTimeout   = 25 * time.Second
	scenarioGuideMaxOutput = 16 * 1024
)

type scenarioGuideStep struct {
	Title, Instruction, Command, Explanation string
	AcceptExit                               []int
	OutputContains                           string
}

// ScenarioGuideView exposes the current step and feedback from the last success.
type ScenarioGuideView struct {
	Step       int                    `json:"step"`
	Total      int                    `json:"total"`
	Generation int                    `json:"generation"`
	Current    *ScenarioGuideStepView `json:"current,omitempty"`
	Completed  string                 `json:"completed,omitempty"`
}

// ScenarioGuideStepView contains the instructions for a single step.
type ScenarioGuideStepView struct {
	Title       string `json:"title"`
	Instruction string `json:"instruction"`
	Command     string `json:"command"`
	Meaning     string `json:"meaning"`
}

// ScenarioCommandFeedback describes a command from the guided terminal.
type ScenarioCommandFeedback struct {
	Command     string `json:"command"`
	Explanation string `json:"explanation"`
	Status      string `json:"status"`
	ExitCode    *int   `json:"exit_code,omitempty"`
}

// ScenarioGuideResult returns the updated view and feedback for an attempt.
type ScenarioGuideResult struct {
	State           ScenarioView             `json:"state"`
	Accepted        bool                     `json:"accepted"`
	Output          string                   `json:"output"`
	Message         string                   `json:"message"`
	CommandFeedback *ScenarioCommandFeedback `json:"command_feedback,omitempty"`
}

func hasScenarioGuide(sc *content.Scenario) bool {
	return sc.Status == content.StatusReady && sc.Runtime.Type == content.RuntimeIncus && !sc.Runtime.Privileged && len(scenarioGuideLessons[sc.ID]) > 0
}

func scenarioGuideView(run ports.ScenarioRun, dictionary []content.DictionaryEntry) (*ScenarioGuideView, error) {
	steps := scenarioGuideLessons[run.ContentID]
	if len(steps) == 0 || run.GuideStep < 0 || run.GuideStep > len(steps) {
		return nil, fmt.Errorf("%w: guide progress is unavailable", ErrInvalidState)
	}
	v := &ScenarioGuideView{Step: run.GuideStep, Total: len(steps), Generation: run.GuideGeneration}
	if v.Step > 0 {
		v.Completed = steps[v.Step-1].Explanation
	}
	if v.Step < v.Total {
		current := steps[v.Step]
		v.Current = &ScenarioGuideStepView{Title: current.Title, Instruction: current.Instruction,
			Command: current.Command, Meaning: explainScenarioCommand(current.Command, dictionary)}
	}
	return v, nil
}

// SubmitScenarioGuide executes the authored command for the current step in the learner's instance.
func (s *Service) SubmitScenarioGuide(ctx context.Context, user ports.User, id string, step int, command string, generation *int) (ScenarioGuideResult, error) {
	if step < 0 || generation == nil || *generation < 0 {
		return ScenarioGuideResult{}, fmt.Errorf("%w: invalid guide step or generation", ErrBadRequest)
	}
	defer s.locks.lock(id)()
	l, run, err := s.runningScenarioGuide(ctx, user.ID, id)
	if err != nil {
		return ScenarioGuideResult{}, err
	}
	v, err := s.scenarioView(l, run)
	if err != nil {
		return ScenarioGuideResult{}, err
	}
	out := ScenarioGuideResult{State: v}
	if step != v.Guide.Step || *generation != v.Guide.Generation {
		out.Message = "手順が更新されました。画面に表示された手順を確認してください。"
		return out, nil
	}
	if v.Guide.Current == nil {
		return ScenarioGuideResult{}, fmt.Errorf("%w: the guide is complete", ErrInvalidState)
	}
	current := scenarioGuideLessons[run.ContentID][run.GuideStep]
	if strings.TrimSpace(command) != current.Command {
		out.Message = "表示されたコマンドと一致しません。入力を確認してください。"
		return out, nil
	}
	rt, err := s.runtimeFor(l.RuntimeType)
	if err != nil {
		return ScenarioGuideResult{}, err
	}
	// Keep execution and progress together if the client disconnects mid-command.
	runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), scenarioGuideTimeout+15*time.Second)
	defer cancel()
	res, err := rt.Exec(runCtx, refOf(l), sandbox.ExecRequest{
		Cmd: []string{"/usr/bin/env", "-i", "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", "HOME=/home/ubuntu",
			"USER=ubuntu", "LOGNAME=ubuntu", "LC_ALL=C.UTF-8", "TERM=dumb", "/bin/bash", "--noprofile", "--norc", "-c", current.Command},
		User: sandbox.LearnerUser, WorkDir: workDirFor(l), Timeout: scenarioGuideTimeout, MaxOutput: scenarioGuideMaxOutput,
	})
	if err != nil {
		return ScenarioGuideResult{}, fmt.Errorf("%w: guide exec: %v", ErrSandboxFailed, err)
	}
	// Persist the outcome even when command execution consumed its full budget.
	storeCtx, cancelStore := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelStore()
	return s.applyScenarioGuideResult(storeCtx, run, v, current, res)
}

func (s *Service) runningScenarioGuide(ctx context.Context, userID int64, id string) (session.Session, ports.ScenarioRun, error) {
	l, err := s.ownedSession(ctx, userID, id, session.ModeScenario)
	if err != nil {
		return l, ports.ScenarioRun{}, err
	}
	if err := requireRunning(l); err != nil {
		return l, ports.ScenarioRun{}, err
	}
	run, err := s.store.ScenarioRun(ctx, l.ID)
	if err != nil {
		return l, run, err
	}
	if run.Mode != ScenarioModeGuide || l.RuntimeType != string(content.RuntimeIncus) {
		return l, run, fmt.Errorf("%w: guide mode is unavailable in this session", ErrInvalidState)
	}
	return l, run, nil
}

// observeScenarioGuide describes a command when Bash starts it and evaluates its result when Bash returns.
func (s *Service) observeScenarioGuide(ctx context.Context, userID int64, id string, generation int, command string, res *sandbox.ExecResult) (*ScenarioGuideResult, error) {
	defer s.locks.lock(id)()
	storeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	l, run, err := s.runningScenarioGuide(storeCtx, userID, id)
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidState) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if generation != run.GuideGeneration {
		return nil, nil
	}
	v, err := s.scenarioView(l, run)
	if err != nil {
		return nil, err
	}
	if v.Verified || v.Guide.Current == nil {
		return nil, nil
	}
	feedback := &ScenarioCommandFeedback{Command: command, Explanation: explainScenarioCommand(command, s.catalog.Get().Dictionary), Status: "running"}
	out := ScenarioGuideResult{State: v, CommandFeedback: feedback}
	if res == nil {
		return &out, nil
	}
	feedback.ExitCode = &res.ExitCode
	current := scenarioGuideLessons[run.ContentID][run.GuideStep]
	if !matchesScenarioCommand(current.Command, command) {
		feedback.Status = "other"
		out.Message = fmt.Sprintf("この手順の目的は「%s」です。次のコマンドで確認します。", current.Title)
		if res.ExitCode != 0 {
			feedback.Status = "failed"
			out.Message = scenarioCommandError(*res) + " " + out.Message
		}
		return &out, nil
	}
	out, err = s.applyScenarioGuideResult(storeCtx, run, v, current, *res)
	out.CommandFeedback = feedback
	if out.Accepted {
		feedback.Status = "passed"
	} else {
		if (res.ExitCode == 0 || slices.Contains(current.AcceptExit, res.ExitCode)) && current.OutputContains != "" {
			out.Message = fmt.Sprintf("出力に「%s」が見つかりません。端末の結果を確認してから、もう一度試します。", current.OutputContains)
		} else {
			out.Message = scenarioCommandError(*res)
		}
		feedback.Status = "failed"
	}
	return &out, err
}

func scenarioCommandError(result sandbox.ExecResult) string {
	output := strings.ToLower(string(result.Output))
	switch {
	case result.ExitCode == 127:
		return "コマンドが見つかりません。次のコマンドと名前を見比べてください。"
	case result.ExitCode == 130:
		return "コマンドを中断しました。案内中の手順から続けられます。"
	case result.ExitCode == 126 || strings.Contains(output, "permission denied"):
		return "権限のため実行できませんでした。コマンドの対象と、見本に sudo が付いているか確認してください。"
	case strings.Contains(output, "no such file or directory"):
		return "指定したファイルやディレクトリが見つかりません。パスと現在地を確認してください。"
	case strings.Contains(output, "unrecognized option") || strings.Contains(output, "invalid option"):
		return "認識できないオプションがあります。コマンドに付けた記号と文字を見本と見比べてください。"
	}
	return "想定した結果と異なります。端末に出たメッセージと、次のコマンドの対象を確認してください。"
}

// applyScenarioGuideResult checks the current step and persists progress under the session lock.
func (s *Service) applyScenarioGuideResult(ctx context.Context, run ports.ScenarioRun, state ScenarioView, current scenarioGuideStep, res sandbox.ExecResult) (ScenarioGuideResult, error) {
	defer s.touch(ctx, run.SessionID)
	out := ScenarioGuideResult{State: state, Output: string(res.Output)}
	if res.Truncated {
		out.Output += "\n…（残りの出力は省略しました）"
	}
	if !current.accepts(res) {
		out.Message = "手順で想定した結果が得られませんでした。出力を確認してやり直してください。"
		return out, nil
	}
	run.GuideStep++
	if err := s.store.UpdateScenarioRun(ctx, run); err != nil {
		return ScenarioGuideResult{}, err
	}
	var err error
	out.State.Guide, err = scenarioGuideView(run, s.catalog.Get().Dictionary)
	out.Accepted = true
	return out, err
}

func (step scenarioGuideStep) accepts(res sandbox.ExecResult) bool {
	exitOK := res.ExitCode == 0
	if step.AcceptExit != nil {
		exitOK = slices.Contains(step.AcceptExit, res.ExitCode)
	}
	return exitOK && strings.Contains(string(res.Output), step.OutputContains)
}
