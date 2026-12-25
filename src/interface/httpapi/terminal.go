package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/watawatan1984/linux-gym/src/application/app"
)

// WebSocket close codes (4000-4999 are application-defined).
const (
	closeUnauthorized = 4401
	closeNotFound     = 4404
	closeNotRunning   = 4409
	closeTooMany      = 4429
	closeShellExited  = 4000
	closeServerError  = 4500
)

const (
	wsReadLimit       = 64 << 10
	maxInputBytes     = 16 << 10
	pingInterval      = 25 * time.Second
	clientIdleTimeout = 90 * time.Second
	touchInterval     = 30 * time.Second
)

type clientMsg struct {
	Type string `json:"type"`
	Data string `json:"data,omitempty"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}

type statusMsg struct {
	Type    string `json:"type"`
	State   string `json:"state,omitempty"`
	Message string `json:"message,omitempty"`
}

type guideMsg struct {
	Type  string                  `json:"type"`
	Guide app.ScenarioGuideResult `json:"guide"`
}

func clampSize(cols, rows int) (uint16, uint16, bool) {
	if cols < 10 || cols > 500 || rows < 5 || rows > 200 {
		return 0, 0, false
	}
	return uint16(cols), uint16(rows), true
}

// terminal bridges xterm.js and a sandbox PTY (protocol: docs/api-spec.md).
func (s *Server) terminal(w http.ResponseWriter, r *http.Request) {
	// Cross-site WebSocket hijacking defence: browsers always send Origin.
	if r.Header.Get("Origin") != s.o.Origin.Scheme+"://"+s.o.Origin.Host {
		writeError(w, http.StatusForbidden, "bad_origin", "cross-origin websocket refused")
		return
	}
	p, authErr := s.principal(r)
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{s.o.Origin.Host}})
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(wsReadLimit)
	if authErr != nil {
		c.Close(closeUnauthorized, "login required")
		return
	}
	if p.User.MustChangePassword {
		// Same as every other route: no shell before the forced change.
		c.Close(closeUnauthorized, "password change required")
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// The first message must be a resize so the PTY starts at the right size.
	cols, rows := uint16(80), uint16(24)
	rctx, rcancel := context.WithTimeout(ctx, 10*time.Second)
	_, first, err := c.Read(rctx)
	rcancel()
	if err == nil {
		var m clientMsg
		if json.Unmarshal(first, &m) == nil && m.Type == "resize" {
			if cc, rr, ok := clampSize(m.Cols, m.Rows); ok {
				cols, rows = cc, rr
			}
		}
	}
	var wmu sync.Mutex
	write := func(typ websocket.MessageType, b []byte) error {
		wmu.Lock()
		defer wmu.Unlock()
		wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
		defer wcancel()
		return c.Write(wctx, typ, b)
	}
	writeText := func(m any) { b, _ := json.Marshal(m); _ = write(websocket.MessageText, b) }
	// The sandbox reports guide results synchronously during Read. Relay the
	// terminal bytes first so the learner can see the output before the feedback.
	var guideResults []app.ScenarioGuideResult
	id := r.PathValue("id")
	sh, err := s.svc.OpenTerminalWithGuide(ctx, p.User, id, cols, rows, s.clientIP(r), func(result app.ScenarioGuideResult) {
		guideResults = append(guideResults, result)
	})
	if err != nil {
		switch {
		case errors.Is(err, app.ErrNotFound):
			c.Close(closeNotFound, "no such session")
		case errors.Is(err, app.ErrInvalidState):
			c.Close(closeNotRunning, "session is not running")
		case errors.Is(err, app.ErrLimitReached):
			c.Close(closeTooMany, "too many terminals")
		default:
			s.log.Error("open terminal", "session", id, "err", err)
			c.Close(closeServerError, "terminal unavailable")
		}
		return
	}
	defer sh.Close()

	writeText(statusMsg{Type: "status", State: "connected"})

	// PTY -> browser (binary frames, raw bytes).
	go func() {
		defer cancel()
		buf := make([]byte, 32<<10)
		for {
			n, err := sh.Read(buf)
			if n > 0 {
				if werr := write(websocket.MessageBinary, buf[:n]); werr != nil {
					return
				}
			}
			for _, result := range guideResults {
				writeText(guideMsg{Type: "guide", Guide: result})
			}
			guideResults = guideResults[:0]
			if err != nil {
				writeText(statusMsg{Type: "status", State: "closed", Message: "shell exited"})
				wmu.Lock()
				c.Close(closeShellExited, "shell exited")
				wmu.Unlock()
				return
			}
		}
	}()
	// Keepalive pings from the server side.
	go func() {
		t := time.NewTicker(pingInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				pctx, pcancel := context.WithTimeout(ctx, 10*time.Second)
				err := c.Ping(pctx)
				pcancel()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()

	lastTouch := time.Time{}
	for {
		rctx, rcancel := context.WithTimeout(ctx, clientIdleTimeout)
		typ, data, err := c.Read(rctx)
		rcancel()
		if err != nil {
			return
		}
		if typ != websocket.MessageText {
			continue
		}
		var m clientMsg
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		switch m.Type {
		case "input":
			if len(m.Data) == 0 || len(m.Data) > maxInputBytes {
				continue
			}
			if _, err := sh.Write([]byte(m.Data)); err != nil {
				return
			}
			if time.Since(lastTouch) > touchInterval {
				lastTouch = time.Now()
				s.svc.Touch(ctx, id)
			}
		case "resize":
			if cc, rr, ok := clampSize(m.Cols, m.Rows); ok {
				_ = sh.Resize(ctx, cc, rr)
			}
		case "ping":
			writeText(statusMsg{Type: "pong"})
		}
	}
}
