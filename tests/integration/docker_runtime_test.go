//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/infrastructure/dockerapi"
)

func drillImage() string {
	if v := os.Getenv("LINUXGYM_TEST_DRILL_IMAGE"); v != "" {
		return v
	}
	return "linuxgym-drill:dev"
}

func newRuntime(t *testing.T) *dockerapi.Runtime {
	t.Helper()
	sock := os.Getenv("LINUXGYM_TEST_DOCKER_SOCKET")
	if sock == "" {
		sock = "/var/run/docker.sock"
	}
	rt := dockerapi.NewRuntime(sock)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rt.Ping(ctx); err != nil {
		// CI sets LINUXGYM_REQUIRE_DOCKER=1 so a missing daemon is a failure,
		// never a silently skipped (green) run.
		if os.Getenv("LINUXGYM_REQUIRE_DOCKER") == "1" {
			t.Fatalf("docker not reachable: %v", err)
		}
		t.Skipf("docker not reachable: %v", err)
	}
	return rt
}

func startInstance(t *testing.T, rt *dockerapi.Runtime) sandbox.Ref {
	t.Helper()
	id := strings.ReplaceAll(strings.ToLower(t.Name()), "/", "-")
	if len(id) > 40 {
		id = id[:40]
	}
	spec := sandbox.Spec{
		Name:      "lg-test-" + id + "-" + time.Now().Format("150405.000000")[7:],
		SessionID: "test", Image: drillImage(),
		MemoryBytes: 128 << 20, CPUs: 0.5, PidsLimit: 64,
	}
	spec.Name = strings.ReplaceAll(spec.Name, ".", "")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	ref, err := rt.Create(ctx, spec)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := rt.Destroy(ctx, ref); err != nil {
			t.Errorf("destroy: %v", err)
		}
	})
	return ref
}

func TestDockerExecScriptViaStdin(t *testing.T) {
	rt := newRuntime(t)
	ref := startInstance(t, rt)
	ctx := context.Background()
	res, err := rt.Exec(ctx, ref, sandbox.ExecRequest{
		Cmd:     sandbox.ScriptCommand(),
		Stdin:   []byte("#!/usr/bin/env bash\nset -euo pipefail\necho hello; echo err >&2; id -u; exit 3\n"),
		Timeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if res.ExitCode != 3 {
		t.Fatalf("exit code = %d, want 3 (output %q)", res.ExitCode, res.Output)
	}
	out := string(res.Output)
	for _, want := range []string{"hello", "err", "0"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q missing %q", out, want)
		}
	}
}

func TestDockerExecTimeoutKillsProcess(t *testing.T) {
	rt := newRuntime(t)
	ref := startInstance(t, rt)
	start := time.Now()
	res, err := rt.Exec(context.Background(), ref, sandbox.ExecRequest{Cmd: []string{"sleep", "60"}, Timeout: 1 * time.Second})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if res.ExitCode != 124 {
		t.Fatalf("exit = %d, want 124", res.ExitCode)
	}
	if time.Since(start) > 10*time.Second {
		t.Fatalf("timeout not enforced, took %s", time.Since(start))
	}
}

func TestDockerOutputIsTruncated(t *testing.T) {
	rt := newRuntime(t)
	ref := startInstance(t, rt)
	res, err := rt.Exec(context.Background(), ref, sandbox.ExecRequest{
		Cmd: []string{"bash", "-c", "head -c 300000 /dev/zero | tr '\\0' a"}, MaxOutput: 1000, Timeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("exec: %v", err)
	}
	if len(res.Output) != 1000 || !res.Truncated || res.ExitCode != 0 {
		t.Fatalf("len=%d truncated=%v exit=%d", len(res.Output), res.Truncated, res.ExitCode)
	}
}

func TestDockerSandboxIsolation(t *testing.T) {
	rt := newRuntime(t)
	ref := startInstance(t, rt)
	script := `#!/usr/bin/env bash
set -euo pipefail
# no network interfaces besides loopback
if ls /sys/class/net | grep -vqx lo; then echo "NET_PRESENT"; fi
# root filesystem is read-only
if touch /etc/should-fail 2>/dev/null; then echo "ROOTFS_WRITABLE"; fi
# workspace is writable by the learner
sudo -u ubuntu touch /workspace/ok && echo WORKSPACE_OK
# learner scripts in the workspace are executable (tmpfs mounted with exec)
printf '#!/bin/sh\necho EXEC_OK\n' > /workspace/run.sh && chmod +x /workspace/run.sh && sudo -u ubuntu /workspace/run.sh
# sudo works for the learner
sudo -u ubuntu sudo -n chown root:root /workspace/ok && echo SUDO_OK
# dangerous capabilities are absent (mknod needs CAP_MKNOD)
if mknod /tmp/x b 7 200 2>/dev/null; then echo "MKNOD_ALLOWED"; fi
`
	res, err := rt.Exec(context.Background(), ref, sandbox.ExecRequest{Cmd: sandbox.ScriptCommand(), Stdin: []byte(script), Timeout: 20 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	out := string(res.Output)
	for _, bad := range []string{"NET_PRESENT", "ROOTFS_WRITABLE", "MKNOD_ALLOWED"} {
		if strings.Contains(out, bad) {
			t.Errorf("isolation broken: %s\n%s", bad, out)
		}
	}
	for _, want := range []string{"WORKSPACE_OK", "EXEC_OK", "SUDO_OK"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %s in output (exit %d):\n%s", want, res.ExitCode, out)
		}
	}
}

func TestDockerShellPTY(t *testing.T) {
	rt := newRuntime(t)
	ref := startInstance(t, rt)
	ctx := context.Background()
	sh, err := rt.Shell(ctx, ref, sandbox.ShellRequest{User: "ubuntu", WorkDir: "/workspace", Cols: 100, Rows: 30})
	if err != nil {
		t.Fatal(err)
	}
	defer sh.Close()
	if err := sh.Resize(ctx, 120, 40); err != nil {
		t.Fatalf("resize: %v", err)
	}
	if _, err := io.WriteString(sh, "echo marker-$((40+2)); stty size; whoami; exit\r"); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() { _, _ = io.Copy(&buf, sh); close(done) }()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatalf("shell did not exit; output so far %q", buf.String())
	}
	out := buf.String()
	for _, want := range []string{"marker-42", "40 120", "ubuntu"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q: %q", want, out)
		}
	}
}

// List must report whether an instance is actually running, so that the
// reaper can close sessions whose container died (daemon restart, OOM).
func TestDockerListReportsRunningState(t *testing.T) {
	rt := newRuntime(t)
	ref := startInstance(t, rt)
	find := func() (sandbox.Ref, bool) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		refs, err := rt.List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range refs {
			if r.Name == ref.Name {
				return r, true
			}
		}
		return sandbox.Ref{}, false
	}
	if r, ok := find(); !ok || !r.Running {
		t.Fatalf("fresh instance must be listed as running: %+v %v", r, ok)
	}
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not available to stop the container")
	}
	// `docker kill` only sends the signal and returns before the container
	// has exited; `docker stop` waits for the exit, so the state is settled.
	if out, err := exec.Command("docker", "stop", "-t", "0", ref.Name).CombinedOutput(); err != nil {
		t.Fatalf("docker stop: %v %s", err, out)
	}
	// Even after `docker stop` returns, the list can show the old state for
	// a moment (seen once in CI); the reaper looks again a minute later, so
	// the contract is "reported as stopped soon", not "on the same tick".
	deadline := time.Now().Add(10 * time.Second)
	for {
		r, ok := find()
		if ok && !r.Running {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("stopped instance must be listed as not running: %+v %v", r, ok)
		}
		time.Sleep(200 * time.Millisecond)
	}
}
