package incusapi

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

func guideMarker(g *guideStream, payload string) string {
	return string(g.prefix) + payload + "\a"
}

func TestGuideStreamKeepsEchoOutsideCommandOutput(t *testing.T) {
	var commands []string
	var results []sandbox.ExecResult
	g := newGuideStream(nil, func(command string, result sandbox.ExecResult) {
		commands = append(commands, command)
		results = append(results, result)
	})
	line := "printf 'result'"
	start := guideMarker(g, "begin;"+base64.StdEncoding.EncodeToString([]byte(line)))
	done := guideMarker(g, "done;3")
	otherOSC := "\x1b]777;other;done;0\a"
	input := guideMarker(g, "done;0") + "$ " + line + "\r\n" + start + "result\r\n" + done + otherOSC + "$ "

	var output []byte
	for i := range input {
		output = append(output, g.feed([]byte(input[i:i+1]))...)
	}
	if want := "$ " + line + "\r\nresult\r\n" + otherOSC + "$ "; string(output) != want {
		t.Fatalf("terminal output got %q; want %q", output, want)
	}
	if len(commands) != 1 || commands[0] != line {
		t.Fatalf("observed commands: %q", commands)
	}
	got := results[0]
	if got.ExitCode != 3 || string(got.Output) != "result\r\n" || got.Truncated {
		t.Fatalf("observed result: %+v", got)
	}
}

func TestGuideStreamWaitsForCompletionAndLimitsCapture(t *testing.T) {
	var started []string
	var results []sandbox.ExecResult
	g := newGuideStream(func(command string) { started = append(started, command) },
		func(_ string, result sandbox.ExecResult) { results = append(results, result) })
	start := guideMarker(g, "begin;"+base64.StdEncoding.EncodeToString([]byte("ls")))
	if output := g.feed([]byte(start)); len(output) != 0 || len(results) != 0 {
		t.Fatalf("command advanced before completion: %q, %v", output, results)
	}
	if len(started) != 1 || started[0] != "ls" {
		t.Fatalf("command did not report its start before completion: %q", started)
	}
	full := []byte(strings.Repeat("x", maxGuideOutput+80))
	if got := g.feed(full); !bytes.Equal(got, full) {
		t.Fatal("terminal output itself must not be truncated")
	}
	if output := g.feed([]byte(guideMarker(g, "done;0"))); len(output) != 0 || len(results) != 1 {
		t.Fatalf("invalid completion: %q, %v", output, results)
	}
	if got := results[0]; !got.Truncated || len(got.Output) != maxGuideOutput {
		t.Fatalf("expected bounded capture, got length %d, truncated=%v", len(got.Output), got.Truncated)
	}
}
