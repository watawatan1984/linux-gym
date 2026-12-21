package app

import (
	"context"
	"fmt"

	"github.com/watawatan1984/linux-gym/src/domain/session"
)

// Practice fixtures are selected by ID. Only these built-in scripts run during
// setup, using the same sandbox and setup runner as the existing drills.
var practiceFixtures = map[string]string{
	"navigation":    "sudo -u ubuntu mkdir /workspace/notes",
	"create":        "",
	"read":          "sudo -u ubuntu tee /workspace/notes.txt >/dev/null <<'NOTES'\nmorning\nnoon\nevening\nNOTES\n",
	"copy-move":     "sudo -u ubuntu tee /workspace/original.txt >/dev/null <<'NOTES'\npractice notes\nNOTES\n",
	"write-search":  "",
	"log-report":    practiceLogReport,
	"collect-files": practiceCollectFiles,
	"csv-count":     practiceCSVCount,
	"handoff":       practiceHandoff,
}

// StartPractice starts a fresh beginner lesson. If another session exists, the
// caller must identify the exact session the learner agreed to replace.
func (s *Service) StartPractice(ctx context.Context, userID int64, lessonID, replaceSessionID, ip string) (session.Session, error) {
	setup, ok := practiceFixtures[lessonID]
	if !ok {
		return session.Session{}, ErrNotFound
	}
	defer s.locks.lock(userKey(userID))()
	active, err := s.ActiveSession(ctx, userID)
	if err != nil {
		return session.Session{}, err
	}
	if active != nil && active.ID != replaceSessionID {
		return session.Session{}, fmt.Errorf("%w: 現在の練習環境を確認してから始めてください", ErrInvalidState)
	}
	return s.startSandbox(ctx, userID, ip, lessonID, setup)
}
