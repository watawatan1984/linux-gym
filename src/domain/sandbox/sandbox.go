// Package sandbox defines the port every sandbox backend (Docker, Incus)
// implements. The application layer only talks to this interface.
package sandbox

import (
	"context"
	"errors"
	"io"
	"time"
)

// Label keys stamped on every instance the app creates. Reconciliation only
// ever touches instances carrying LabelApp=AppName.
const (
	LabelApp     = "io.linuxgym.app"
	LabelSession = "io.linuxgym.session"
	AppName      = "linuxgym"
)

// LearnerUser is the unprivileged login inside every sandbox image.
const LearnerUser = "ubuntu"

// ErrUnsupported is returned by a backend that cannot perform an operation
// (e.g. snapshots on Docker).
var ErrUnsupported = errors.New("operation not supported by this sandbox backend")

// ErrNotFound means the instance does not exist.
var ErrNotFound = errors.New("sandbox instance not found")

// BlockDevice is a host block device passed into the instance.
type BlockDevice struct {
	HostPath  string // e.g. /dev/loop10
	GuestPath string // e.g. /dev/xvda
}

// Spec describes an instance to create. Backends must apply every limit;
// a backend that cannot enforce a limit must fail instead of ignoring it.
type Spec struct {
	Name         string
	SessionID    string
	Image        string // docker image ref or incus image alias
	MemoryBytes  int64
	CPUs         float64
	PidsLimit    int64
	DiskBytes    int64 // root disk quota where the backend supports it
	Privileged   bool  // only honoured by backends/configs that allow it
	BlockDevices []BlockDevice
}

// Ref identifies a created instance.
type Ref struct {
	Name      string
	SessionID string
	// Running is filled in by List only: false means the instance exists
	// but is stopped (e.g. after a daemon restart) and cannot be used.
	Running bool
}

// ExecRequest runs a non-interactive command.
type ExecRequest struct {
	Cmd     []string
	User    string // "" = root
	WorkDir string
	Env     []string
	Stdin   []byte
	Timeout time.Duration
	// MaxOutput bounds captured stdout+stderr; extra output is discarded.
	MaxOutput int
}

// ExecResult is the outcome of ExecRequest.
type ExecResult struct {
	ExitCode  int
	Output    []byte // combined stdout+stderr, truncated to MaxOutput
	Truncated bool
}

// ShellRequest opens an interactive PTY.
type ShellRequest struct {
	User    string
	WorkDir string
	Env     []string
	Cols    uint16
	Rows    uint16
	// OnCommandStart observes the command accepted by Bash before it produces output.
	OnCommandStart func(command string)
	// OnCommand observes a completed command in a guided Incus terminal.
	// It runs while reading the PTY and never executes the command itself.
	OnCommand func(command string, result ExecResult)
}

// Shell is an attached PTY. Read returns raw terminal output; Write sends
// keystrokes. Close terminates the attachment (the process may linger and is
// cleaned up by the caller).
type Shell interface {
	io.ReadWriteCloser
	Resize(ctx context.Context, cols, rows uint16) error
}

// Runtime is a sandbox backend.
type Runtime interface {
	Kind() string
	// Create creates and starts an instance. On error, partial resources
	// must be cleaned up by the backend before returning.
	Create(ctx context.Context, spec Spec) (Ref, error)
	Exec(ctx context.Context, ref Ref, req ExecRequest) (ExecResult, error)
	Shell(ctx context.Context, ref Ref, req ShellRequest) (Shell, error)
	Snapshot(ctx context.Context, ref Ref, name string) error
	Restore(ctx context.Context, ref Ref, name string) error
	// Destroy removes the instance. Destroying a missing instance is not an error.
	Destroy(ctx context.Context, ref Ref) error
	// List returns every instance labelled as owned by this app.
	List(ctx context.Context) ([]Ref, error)
	Ping(ctx context.Context) error
}

// ScriptCommand is the command used to run trusted setup/verify scripts.
// The script is fed through stdin so it never touches the learner-visible
// filesystem, and the environment is reset so learner dotfiles, aliases and
// PATH tweaks cannot influence grading.
func ScriptCommand() []string {
	return []string{
		"/usr/bin/env", "-i",
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"LC_ALL=C.UTF-8", "HOME=/root", "TERM=dumb",
		"/bin/bash", "--noprofile", "--norc", "-s",
	}
}
