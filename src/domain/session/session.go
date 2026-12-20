// Package session models a lab session (one sandbox instance bound to one
// learner) and its lifecycle state machine.
package session

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Mode is what the session is used for.
type Mode string

const (
	ModeDrill    Mode = "drill"
	ModeScenario Mode = "scenario"
	ModeSandbox  Mode = "sandbox"
)

// Status is the lifecycle state.
type Status string

const (
	StatusProvisioning Status = "provisioning"
	StatusRunning      Status = "running"
	StatusResetting    Status = "resetting"
	StatusTerminating  Status = "terminating"
	StatusTerminated   Status = "terminated"
	StatusFailed       Status = "failed"
)

// EndReason records why a session ended (for audit and metrics).
type EndReason string

const (
	EndUser       EndReason = "user"
	EndReplaced   EndReason = "replaced"
	EndIdle       EndReason = "idle_timeout"
	EndMaxAge     EndReason = "max_lifetime"
	EndCompleted  EndReason = "completed"
	EndError      EndReason = "error"
	EndReconciled EndReason = "reconciled"
)

var transitions = map[Status][]Status{
	StatusProvisioning: {StatusRunning, StatusFailed, StatusTerminating},
	StatusRunning:      {StatusResetting, StatusTerminating, StatusFailed},
	StatusResetting:    {StatusRunning, StatusFailed, StatusTerminating},
	StatusTerminating:  {StatusTerminated, StatusFailed},
	StatusFailed:       {StatusTerminating, StatusTerminated},
	StatusTerminated:   {},
}

// ErrInvalidTransition is returned for a forbidden state change.
var ErrInvalidTransition = errors.New("invalid session state transition")

// CanTransition reports whether from -> to is allowed.
func CanTransition(from, to Status) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// Active reports whether the status still holds sandbox resources.
func (s Status) Active() bool {
	return s != StatusTerminated
}

// Session is a lab session.
type Session struct {
	ID               string
	UserID           int64
	Mode             Mode
	RuntimeType      string
	InstanceName     string
	Status           Status
	CurrentContentID string
	AllocatedLoops   []int
	CreatedAt        time.Time
	LastActiveAt     time.Time
	EndedAt          *time.Time
	EndReason        EndReason
}

// Transition moves the session to a new status or returns an error.
func (s *Session) Transition(to Status) error {
	if !CanTransition(s.Status, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, s.Status, to)
	}
	s.Status = to
	return nil
}

// IdleFor returns how long the session has been idle at now.
func (s *Session) IdleFor(now time.Time) time.Duration { return now.Sub(s.LastActiveAt) }

// Age returns how long the session has existed at now.
func (s *Session) Age(now time.Time) time.Duration { return now.Sub(s.CreatedAt) }

// NewID returns a random 128-bit session id in hex. Sandbox instance names
// are derived from it, so it must be unguessable and DNS-label safe.
func NewID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// InstanceNameFor derives the sandbox instance name for a session id.
// "lg-" + first 20 hex chars keeps it < 63 chars and DNS-safe.
func InstanceNameFor(id string) string {
	if len(id) > 20 {
		id = id[:20]
	}
	return "lg-" + id
}
