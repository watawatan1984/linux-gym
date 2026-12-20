package dockerapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

// learnerCaps is the minimal capability set that keeps sudo, chmod/chown
// and kill working for drills. Everything else (SYS_ADMIN, NET_*, MKNOD,
// SYS_PTRACE, ...) stays dropped.
var learnerCaps = []string{"CHOWN", "DAC_OVERRIDE", "FOWNER", "FSETID", "KILL", "SETUID", "SETGID", "AUDIT_WRITE"}

// Runtime is the Docker sandbox backend used for drills and dictionary
// sandboxes. It never creates privileged containers, never attaches
// networks and never mounts host paths.
type Runtime struct {
	c *Client
	// WorkspaceBytes sizes the /workspace tmpfs.
	WorkspaceBytes int64
}

// NewRuntime returns a Docker backend bound to socket.
func NewRuntime(socket string) *Runtime {
	return &Runtime{c: NewClient(socket), WorkspaceBytes: 128 << 20}
}

// Client exposes the raw client (used by doctor checks).
func (r *Runtime) Client() *Client { return r.c }

// Kind implements sandbox.Runtime.
func (r *Runtime) Kind() string { return "docker" }

// Ping implements sandbox.Runtime.
func (r *Runtime) Ping(ctx context.Context) error { return r.c.Ping(ctx) }

func validateSpec(spec sandbox.Spec) error {
	switch {
	case spec.Privileged:
		return errors.New("docker backend refuses privileged instances")
	case len(spec.BlockDevices) > 0:
		return errors.New("docker backend does not support block devices")
	case spec.MemoryBytes < 32<<20:
		return errors.New("memory limit must be at least 32MiB")
	case spec.CPUs <= 0 || spec.CPUs > 8:
		return errors.New("cpu limit must be within (0, 8]")
	case spec.PidsLimit < 16:
		return errors.New("pids limit must be at least 16")
	case spec.Name == "" || spec.Image == "":
		return errors.New("name and image are required")
	}
	return nil
}

// containerConfig builds the hardened container definition. Exported for
// tests via BuildConfig.
func (r *Runtime) containerConfig(spec sandbox.Spec) ContainerConfig {
	init := true
	pids := spec.PidsLimit
	ws := r.WorkspaceBytes
	cfg := ContainerConfig{
		Image:           spec.Image,
		Cmd:             []string{"sleep", "infinity"},
		Hostname:        "dojo",
		WorkingDir:      "/workspace",
		User:            "0:0",
		NetworkDisabled: true,
		Labels: map[string]string{
			sandbox.LabelApp:     sandbox.AppName,
			sandbox.LabelSession: spec.SessionID,
		},
	}
	h := &cfg.HostConfig
	h.NetworkMode = "none"
	h.Memory = spec.MemoryBytes
	h.MemorySwap = spec.MemoryBytes // no swap beyond the memory limit
	h.NanoCpus = int64(spec.CPUs * 1e9)
	h.PidsLimit = &pids
	h.CapDrop = []string{"ALL"}
	h.CapAdd = learnerCaps
	h.ReadonlyRootfs = true
	h.Tmpfs = map[string]string{
		"/workspace":   fmt.Sprintf("rw,exec,nosuid,nodev,size=%d,uid=1000,gid=1000,mode=0755", ws),
		"/tmp":         "rw,noexec,nosuid,nodev,size=64m,mode=1777",
		"/var/tmp":     "rw,noexec,nosuid,nodev,size=16m,mode=1777",
		"/home/ubuntu": "rw,exec,nosuid,nodev,size=32m,uid=1000,gid=1000,mode=0750",
		"/root":        "rw,noexec,nosuid,nodev,size=8m,mode=0700",
		"/run":         "rw,noexec,nosuid,nodev,size=8m,mode=0755",
	}
	h.Init = &init
	h.LogConfig.Type = "none"
	// Docker applies its default seccomp and AppArmor profiles automatically;
	// `linuxgym doctor` verifies both are active on the host.
	h.OomScoreAdj = 800 // the sandbox dies before the app under memory pressure
	h.RestartPolicy.Name = "no"
	h.Ulimits = []Ulimit{{Name: "nofile", Soft: 1024, Hard: 1024}, {Name: "fsize", Soft: ws, Hard: ws}}
	return cfg
}

// BuildConfig returns the container config for spec (for tests/audits).
func (r *Runtime) BuildConfig(spec sandbox.Spec) (ContainerConfig, error) {
	if err := validateSpec(spec); err != nil {
		return ContainerConfig{}, err
	}
	return r.containerConfig(spec), nil
}

// Create implements sandbox.Runtime.
func (r *Runtime) Create(ctx context.Context, spec sandbox.Spec) (sandbox.Ref, error) {
	cfg, err := r.BuildConfig(spec)
	if err != nil {
		return sandbox.Ref{}, err
	}
	id, err := r.c.CreateContainer(ctx, spec.Name, cfg)
	if err != nil {
		return sandbox.Ref{}, err
	}
	ref := sandbox.Ref{Name: spec.Name, SessionID: spec.SessionID}
	if err := r.c.StartContainer(ctx, id); err != nil {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		_ = r.c.RemoveContainer(cctx, id)
		return sandbox.Ref{}, err
	}
	return ref, nil
}

// Exec implements sandbox.Runtime. A timeout is enforced inside the
// container with coreutils timeout(1) so the process is really killed (the
// Docker API has no exec-kill), and on the client side as a backstop.
func (r *Runtime) Exec(ctx context.Context, ref sandbox.Ref, req sandbox.ExecRequest) (sandbox.ExecResult, error) {
	if len(req.Cmd) == 0 {
		return sandbox.ExecResult{}, errors.New("empty command")
	}
	cmd := req.Cmd
	if req.Timeout > 0 {
		secs := int(req.Timeout / time.Second)
		if secs < 1 {
			secs = 1
		}
		cmd = append([]string{"/usr/bin/timeout", "-k", "2s", strconv.Itoa(secs) + "s"}, cmd...)
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout+10*time.Second)
		defer cancel()
	}
	limit := req.MaxOutput
	if limit <= 0 {
		limit = 64 * 1024
	}
	id, err := r.c.CreateExec(ctx, ref.Name, ExecConfig{
		AttachStdin: req.Stdin != nil, AttachStdout: true, AttachStderr: true,
		Cmd: cmd, User: req.User, WorkingDir: req.WorkDir, Env: req.Env,
	})
	if err != nil {
		if IsNotFound(err) {
			return sandbox.ExecResult{}, sandbox.ErrNotFound
		}
		return sandbox.ExecResult{}, err
	}
	conn, err := r.c.StartExec(ctx, id, false)
	if err != nil {
		return sandbox.ExecResult{}, err
	}
	defer conn.Close()
	writeErr := make(chan error, 1)
	go func() {
		var werr error
		if req.Stdin != nil {
			_, werr = conn.Write(req.Stdin)
		}
		if cerr := conn.CloseWrite(); werr == nil {
			werr = cerr
		}
		writeErr <- werr
	}()
	var buf bytes.Buffer
	truncated, rerr := Demux(conn, &buf, limit)
	if rerr != nil {
		if ctx.Err() != nil {
			return sandbox.ExecResult{}, fmt.Errorf("exec: %w", ctx.Err())
		}
		return sandbox.ExecResult{}, fmt.Errorf("exec read: %w", rerr)
	}
	if werr := <-writeErr; werr != nil && !isClosedErr(werr) {
		return sandbox.ExecResult{}, fmt.Errorf("exec stdin: %w", werr)
	}
	// The stream closes slightly before the daemon records the exit code.
	for i := 0; i < 50; i++ {
		ins, err := r.c.InspectExec(ctx, id)
		if err != nil {
			return sandbox.ExecResult{}, err
		}
		if !ins.Running {
			return sandbox.ExecResult{ExitCode: ins.ExitCode, Output: buf.Bytes(), Truncated: truncated}, nil
		}
		select {
		case <-ctx.Done():
			return sandbox.ExecResult{}, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
	return sandbox.ExecResult{}, errors.New("exec did not report an exit code")
}

func isClosedErr(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "use of closed network connection") || strings.Contains(err.Error(), "broken pipe"))
}

type shell struct {
	conn *HijackedConn
	r    *Runtime
	id   string
}

func (s *shell) Read(p []byte) (int, error)  { return s.conn.Read(p) }
func (s *shell) Write(p []byte) (int, error) { return s.conn.Write(p) }
func (s *shell) Close() error                { return s.conn.Close() }
func (s *shell) Resize(ctx context.Context, cols, rows uint16) error {
	return s.r.c.ResizeExec(ctx, s.id, cols, rows)
}

// Shell implements sandbox.Runtime.
func (r *Runtime) Shell(ctx context.Context, ref sandbox.Ref, req sandbox.ShellRequest) (sandbox.Shell, error) {
	cols, rows := req.Cols, req.Rows
	if cols == 0 || rows == 0 {
		cols, rows = 80, 24
	}
	env := append([]string{"TERM=xterm-256color", "LANG=C.UTF-8", "HOME=/home/" + req.User, "USER=" + req.User}, req.Env...)
	id, err := r.c.CreateExec(ctx, ref.Name, ExecConfig{
		AttachStdin: true, AttachStdout: true, AttachStderr: true, Tty: true,
		Cmd: []string{"/bin/bash", "-l"}, User: req.User, WorkingDir: req.WorkDir, Env: env,
		ConsoleSize: []uint{uint(rows), uint(cols)},
	})
	if err != nil {
		if IsNotFound(err) {
			return nil, sandbox.ErrNotFound
		}
		return nil, err
	}
	// The attachment must outlive the request context; it is closed
	// explicitly by the caller.
	conn, err := r.c.StartExec(context.WithoutCancel(ctx), id, true)
	if err != nil {
		return nil, err
	}
	return &shell{conn: conn, r: r, id: id}, nil
}

// Snapshot implements sandbox.Runtime (unsupported on Docker).
func (r *Runtime) Snapshot(context.Context, sandbox.Ref, string) error { return sandbox.ErrUnsupported }

// Restore implements sandbox.Runtime (unsupported on Docker).
func (r *Runtime) Restore(context.Context, sandbox.Ref, string) error { return sandbox.ErrUnsupported }

// Destroy implements sandbox.Runtime.
func (r *Runtime) Destroy(ctx context.Context, ref sandbox.Ref) error {
	err := r.c.RemoveContainer(ctx, ref.Name)
	if IsNotFound(err) {
		return nil
	}
	return err
}

// List implements sandbox.Runtime.
func (r *Runtime) List(ctx context.Context) ([]sandbox.Ref, error) {
	cs, err := r.c.ListContainers(ctx, sandbox.LabelApp, sandbox.AppName)
	if err != nil {
		return nil, err
	}
	out := make([]sandbox.Ref, 0, len(cs))
	for _, c := range cs {
		name := c.ID
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		out = append(out, sandbox.Ref{Name: name, SessionID: c.Labels[sandbox.LabelSession], Running: c.State == "running"})
	}
	return out, nil
}
