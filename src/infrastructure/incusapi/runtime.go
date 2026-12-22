// Package incusapi is the Incus sandbox backend for scenarios, speaking the
// stable Incus REST API (/1.0) over the local unix socket. Instances carry
// user.io.linuxgym.* config keys so reconciliation only touches our own.
//
// Status: implemented against the documented REST API and unit-tested with
// a protocol fake; it has NOT yet been exercised against a real Incus
// daemon in CI (see docs/plan/enterprise-plan.md, "未検証事項").
package incusapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
)

const (
	cfgApp     = "user." + sandbox.LabelApp
	cfgSession = "user." + sandbox.LabelSession
)

// Runtime implements sandbox.Runtime on Incus.
type Runtime struct {
	http        *http.Client
	base        string // e.g. http://incus (host is ignored with the unix dialer)
	project     string
	storagePool string
	// AllowPrivileged must be true for privileged specs to be honoured.
	AllowPrivileged bool
}

// New returns an Incus runtime using a unix socket.
func New(socket, project, storagePool string) *Runtime {
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socket)
		},
		MaxIdleConns:    4,
		IdleConnTimeout: 30 * time.Second,
	}
	return &Runtime{http: &http.Client{Transport: tr}, base: "http://incus", project: project, storagePool: storagePool}
}

// NewWithClient is used by tests (httptest server).
func NewWithClient(c *http.Client, base, project, pool string) *Runtime {
	return &Runtime{http: c, base: strings.TrimSuffix(base, "/"), project: project, storagePool: pool}
}

// Kind implements sandbox.Runtime.
func (r *Runtime) Kind() string { return "incus" }

type response struct {
	Type       string          `json:"type"`
	Status     string          `json:"status"`
	StatusCode int             `json:"status_code"`
	Operation  string          `json:"operation"`
	ErrorCode  int             `json:"error_code"`
	Error      string          `json:"error"`
	Metadata   json.RawMessage `json:"metadata"`
}

// APIError is an Incus error response.
type APIError struct {
	Code int
	Msg  string
}

func (e *APIError) Error() string { return fmt.Sprintf("incus: %d: %s", e.Code, e.Msg) }

func isNotFound(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Code == http.StatusNotFound
}

func (r *Runtime) url(path string, q url.Values) string {
	if q == nil {
		q = url.Values{}
	}
	if r.project != "" {
		q.Set("project", r.project)
	}
	return r.base + path + "?" + q.Encode()
}

func (r *Runtime) call(ctx context.Context, method, path string, q url.Values, body any) (*response, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, r.url(path, q), rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("incus %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	var out response
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("incus %s %s: decode: %w (http %d)", method, path, err, resp.StatusCode)
	}
	if out.Type == "error" || resp.StatusCode >= 400 {
		code := out.ErrorCode
		if code == 0 {
			code = resp.StatusCode
		}
		return nil, &APIError{Code: code, Msg: out.Error}
	}
	return &out, nil
}

type operation struct {
	ID         string          `json:"id"`
	Status     string          `json:"status"`
	StatusCode int             `json:"status_code"`
	Err        string          `json:"err"`
	Metadata   json.RawMessage `json:"metadata"`
}

// wait blocks until an async operation finishes and returns it.
func (r *Runtime) wait(ctx context.Context, opPath string) (*operation, error) {
	timeout := 120
	if dl, ok := ctx.Deadline(); ok {
		timeout = int(math.Max(1, time.Until(dl).Seconds()))
	}
	resp, err := r.call(ctx, http.MethodGet, opPath+"/wait", url.Values{"timeout": {strconv.Itoa(timeout)}}, nil)
	if err != nil {
		return nil, err
	}
	var op operation
	if err := json.Unmarshal(resp.Metadata, &op); err != nil {
		return nil, err
	}
	if op.StatusCode >= 400 || strings.EqualFold(op.Status, "Failure") {
		return &op, fmt.Errorf("incus operation failed: %s", op.Err)
	}
	if strings.EqualFold(op.Status, "Running") || op.StatusCode == 103 {
		return &op, fmt.Errorf("incus operation %s still running after wait", op.ID)
	}
	return &op, nil
}

func (r *Runtime) async(ctx context.Context, method, path string, body any) (*operation, error) {
	resp, err := r.call(ctx, method, path, nil, body)
	if err != nil {
		return nil, err
	}
	if resp.Type != "async" || resp.Operation == "" {
		return &operation{Metadata: resp.Metadata}, nil
	}
	return r.wait(ctx, strings.SplitN(resp.Operation, "?", 2)[0])
}

// InstanceRequest builds the create body (exported for tests/audits).
func (r *Runtime) InstanceRequest(spec sandbox.Spec) (map[string]any, error) {
	if spec.Name == "" || spec.Image == "" {
		return nil, errors.New("name and image are required")
	}
	if spec.Privileged && !r.AllowPrivileged {
		return nil, errors.New("privileged instances are disabled by configuration")
	}
	if spec.MemoryBytes < 64<<20 || spec.CPUs <= 0 || spec.PidsLimit < 16 {
		return nil, errors.New("memory, cpu and pids limits are mandatory")
	}
	cfg := map[string]string{
		cfgApp:                  sandbox.AppName,
		cfgSession:              spec.SessionID,
		"limits.memory":         fmt.Sprintf("%dMiB", spec.MemoryBytes>>20),
		"limits.memory.swap":    "false",
		"limits.memory.enforce": "hard",
		"limits.cpu":            strconv.Itoa(int(math.Ceil(spec.CPUs))),
		"limits.processes":      strconv.FormatInt(spec.PidsLimit, 10),
		"security.nesting":      "false",
		"security.privileged":   strconv.FormatBool(spec.Privileged),
		"boot.autostart":        "false",
	}
	root := map[string]string{"type": "disk", "path": "/", "pool": r.storagePool}
	if spec.DiskBytes > 0 {
		root["size"] = fmt.Sprintf("%dMiB", spec.DiskBytes>>20)
	}
	devices := map[string]map[string]string{"root": root}
	for i, d := range spec.BlockDevices {
		if !strings.HasPrefix(d.HostPath, "/dev/") || !strings.HasPrefix(d.GuestPath, "/dev/") {
			return nil, fmt.Errorf("invalid block device %+v", d)
		}
		devices[fmt.Sprintf("disk%d", i)] = map[string]string{"type": "unix-block", "source": d.HostPath, "path": d.GuestPath}
	}
	if len(spec.BlockDevices) > 0 {
		// Software RAID labs: let the (privileged, ADR-0005) container open
		// md block devices (major 9), which mdadm creates on demand. Only
		// the md major is allowed, not arbitrary host block devices.
		cfg["raw.lxc"] = "lxc.cgroup2.devices.allow = b 9:* rwm"
		// The container AppArmor profile denies block-device mounts; allow
		// ext4 from the passed-through disks and md arrays only.
		cfg["raw.apparmor"] = "mount fstype=ext4 /dev/xvd* -> /**,\nmount fstype=ext4 /dev/md* -> /**,"
	}
	return map[string]any{
		"name": spec.Name, "type": "container",
		"source": map[string]string{"type": "image", "alias": spec.Image},
		// No profiles: the instance gets no NIC (network isolation) and no
		// settings we did not choose explicitly.
		"profiles": []string{},
		"config":   cfg, "devices": devices,
	}, nil
}

// Create implements sandbox.Runtime.
func (r *Runtime) Create(ctx context.Context, spec sandbox.Spec) (sandbox.Ref, error) {
	body, err := r.InstanceRequest(spec)
	if err != nil {
		return sandbox.Ref{}, err
	}
	ref := sandbox.Ref{Name: spec.Name, SessionID: spec.SessionID}
	if _, err := r.async(ctx, http.MethodPost, "/1.0/instances", body); err != nil {
		return sandbox.Ref{}, fmt.Errorf("create instance: %w", err)
	}
	if _, err := r.async(ctx, http.MethodPut, "/1.0/instances/"+url.PathEscape(spec.Name)+"/state", map[string]any{"action": "start", "timeout": 60}); err != nil {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		_ = r.Destroy(cctx, ref)
		return sandbox.Ref{}, fmt.Errorf("start instance: %w", err)
	}
	if err := r.waitReady(ctx, ref); err != nil {
		cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		_ = r.Destroy(cctx, ref)
		return sandbox.Ref{}, err
	}
	return ref, nil
}

// waitReady waits until systemd inside the instance has finished booting
// (is-system-running returns running or degraded) and exec works.
func (r *Runtime) waitReady(ctx context.Context, ref sandbox.Ref) error {
	deadline := time.Now().Add(90 * time.Second)
	// "running" or "degraded" means boot finished. Right after start the
	// systemd bus may not exist yet ("Failed to connect to bus"), which
	// prints nothing useful: keep polling until a real state comes back.
	const probe = `s=$(systemctl is-system-running --wait 2>/dev/null); case "$s" in running|degraded) exit 0;; esac; exit 1`
	for {
		res, err := r.Exec(ctx, ref, sandbox.ExecRequest{Cmd: []string{"/bin/sh", "-c", probe}, Timeout: 30 * time.Second})
		if err == nil && res.ExitCode == 0 {
			return nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return fmt.Errorf("instance did not become ready (last exit %d): %v", res.ExitCode, err)
		}
		time.Sleep(250 * time.Millisecond) // learners wait for this: poll often
	}
}

type execFDs struct {
	FDs map[string]string `json:"fds"`
}

func (r *Runtime) wsURL(opID, secret string) string {
	u := strings.Replace(r.base, "http", "ws", 1)
	return u + "/1.0/operations/" + url.PathEscape(opID) + "/websocket?" + url.Values{"secret": {secret}}.Encode()
}

func (r *Runtime) dialWS(ctx context.Context, opID, secret string) (*websocket.Conn, error) {
	c, _, err := websocket.Dial(ctx, r.wsURL(opID, secret), &websocket.DialOptions{HTTPClient: r.http})
	if err != nil {
		return nil, err
	}
	c.SetReadLimit(1 << 20)
	return c, nil
}

func (r *Runtime) startExec(ctx context.Context, name string, body map[string]any) (opID string, fds map[string]string, err error) {
	resp, err := r.call(ctx, http.MethodPost, "/1.0/instances/"+url.PathEscape(name)+"/exec", nil, body)
	if err != nil {
		if isNotFound(err) {
			return "", nil, sandbox.ErrNotFound
		}
		return "", nil, err
	}
	var op operation
	if err := json.Unmarshal(resp.Metadata, &op); err != nil {
		return "", nil, err
	}
	var md execFDs
	if err := json.Unmarshal(op.Metadata, &md); err != nil {
		return "", nil, err
	}
	if op.ID == "" {
		op.ID = strings.TrimPrefix(strings.SplitN(resp.Operation, "?", 2)[0], "/1.0/operations/")
	}
	return op.ID, md.FDs, nil
}

func uidFor(user string) (int, error) {
	switch user {
	case "", "root":
		return 0, nil
	case sandbox.LearnerUser:
		return 1000, nil
	}
	return 0, fmt.Errorf("unknown user %q", user)
}

func envMap(env []string) map[string]string {
	m := map[string]string{}
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[k] = v
		}
	}
	return m
}

// Exec implements sandbox.Runtime.
func (r *Runtime) Exec(ctx context.Context, ref sandbox.Ref, req sandbox.ExecRequest) (sandbox.ExecResult, error) {
	cmd := req.Cmd
	if req.Timeout > 0 {
		cmd = append([]string{"/usr/bin/timeout", "-k", "2s", strconv.Itoa(int(math.Max(1, req.Timeout.Seconds()))) + "s"}, cmd...)
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout+15*time.Second)
		defer cancel()
	}
	uid, err := uidFor(req.User)
	if err != nil {
		return sandbox.ExecResult{}, err
	}
	body := map[string]any{"command": cmd, "environment": envMap(req.Env), "wait-for-websocket": true, "interactive": false,
		"user": uid, "group": uid, "record-output": false}
	if req.WorkDir != "" {
		body["cwd"] = req.WorkDir
	}
	opID, fds, err := r.startExec(ctx, ref.Name, body)
	if err != nil {
		return sandbox.ExecResult{}, err
	}
	limit := req.MaxOutput
	if limit <= 0 {
		limit = 64 * 1024
	}
	conns := map[string]*websocket.Conn{}
	for _, k := range []string{"control", "0", "1", "2"} {
		c, err := r.dialWS(ctx, opID, fds[k])
		if err != nil {
			for _, cc := range conns {
				cc.CloseNow()
			}
			return sandbox.ExecResult{}, fmt.Errorf("exec websocket %s: %w", k, err)
		}
		conns[k] = c
	}
	defer func() {
		for _, c := range conns {
			c.CloseNow()
		}
	}()
	// stdin: send then close (EOF).
	go func() {
		if len(req.Stdin) > 0 {
			_ = conns["0"].Write(ctx, websocket.MessageBinary, req.Stdin)
		}
		_ = conns["0"].Close(websocket.StatusNormalClosure, "")
	}()
	var mu sync.Mutex
	var out bytes.Buffer
	truncated := false
	var wg sync.WaitGroup
	for _, k := range []string{"1", "2"} {
		wg.Add(1)
		go func(c *websocket.Conn) {
			defer wg.Done()
			for {
				_, data, err := c.Read(ctx)
				if err != nil {
					return
				}
				mu.Lock()
				room := limit - out.Len()
				if room < len(data) {
					truncated = true
					if room > 0 {
						out.Write(data[:room])
					}
				} else {
					out.Write(data)
				}
				mu.Unlock()
			}
		}(conns[k])
	}
	op, err := r.wait(ctx, "/1.0/operations/"+url.PathEscape(opID))
	wg.Wait()
	if err != nil {
		return sandbox.ExecResult{}, err
	}
	var md struct {
		Return *int `json:"return"`
	}
	if err := json.Unmarshal(op.Metadata, &md); err != nil {
		return sandbox.ExecResult{}, fmt.Errorf("exec result: %w", err)
	}
	if md.Return == nil {
		return sandbox.ExecResult{}, errors.New("exec result contains no exit status")
	}
	return sandbox.ExecResult{ExitCode: *md.Return, Output: out.Bytes(), Truncated: truncated}, nil
}

type shell struct {
	data    *websocket.Conn
	control *websocket.Conn
	ctx     context.Context
	cancel  context.CancelFunc
	buf     []byte
	guide   *guideStream
}

func (s *shell) Read(p []byte) (int, error) {
	for len(s.buf) == 0 {
		_, b, err := s.data.Read(s.ctx)
		if err != nil {
			return 0, io.EOF
		}
		if s.guide != nil {
			b = s.guide.feed(b)
			if len(b) == 0 {
				// The bridge can deliver a guide event even
				// when this packet contains only guide markers.
				return 0, nil
			}
		}
		s.buf = b
	}
	n := copy(p, s.buf)
	s.buf = s.buf[n:]
	return n, nil
}

func (s *shell) Write(p []byte) (int, error) {
	if err := s.data.Write(s.ctx, websocket.MessageBinary, p); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (s *shell) Close() error {
	// SIGHUP the session leader so the shell and its children exit.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	b, _ := json.Marshal(map[string]any{"command": "signal", "signal": 1})
	_ = s.control.Write(ctx, websocket.MessageText, b)
	s.cancel()
	s.data.CloseNow()
	return s.control.Close(websocket.StatusNormalClosure, "")
}

func (s *shell) Resize(ctx context.Context, cols, rows uint16) error {
	b, _ := json.Marshal(map[string]any{"command": "window-resize", "args": map[string]string{"width": strconv.Itoa(int(cols)), "height": strconv.Itoa(int(rows))}})
	return s.control.Write(ctx, websocket.MessageText, b)
}

// Shell implements sandbox.Runtime.
func (r *Runtime) Shell(ctx context.Context, ref sandbox.Ref, req sandbox.ShellRequest) (sandbox.Shell, error) {
	uid, err := uidFor(req.User)
	if err != nil {
		return nil, err
	}
	cols, rows := req.Cols, req.Rows
	if cols == 0 || rows == 0 {
		cols, rows = 80, 24
	}
	env := envMap(append([]string{"TERM=xterm-256color", "LANG=C.UTF-8", "HOME=/home/" + req.User, "USER=" + req.User}, req.Env...))
	command := []string{"/bin/bash", "-l"}
	var guide *guideStream
	if req.OnCommandStart != nil || req.OnCommand != nil {
		guide = newGuideStream(req.OnCommandStart, req.OnCommand)
		env["LINUXGYM_GUIDE_TOKEN"] = guide.token
		command = guidedBashCommand()
	}
	body := map[string]any{"command": command, "environment": env, "wait-for-websocket": true, "interactive": true,
		"width": cols, "height": rows, "user": uid, "group": uid, "cwd": req.WorkDir}
	opID, fds, err := r.startExec(ctx, ref.Name, body)
	if err != nil {
		return nil, err
	}
	sctx, cancel := context.WithCancel(context.Background())
	data, err := r.dialWS(sctx, opID, fds["0"])
	if err != nil {
		cancel()
		return nil, err
	}
	control, err := r.dialWS(sctx, opID, fds["control"])
	if err != nil {
		data.CloseNow()
		cancel()
		return nil, err
	}
	return &shell{data: data, control: control, ctx: sctx, cancel: cancel, guide: guide}, nil
}

// Snapshot implements sandbox.Runtime.
func (r *Runtime) Snapshot(ctx context.Context, ref sandbox.Ref, name string) error {
	_, err := r.async(ctx, http.MethodPost, "/1.0/instances/"+url.PathEscape(ref.Name)+"/snapshots", map[string]any{"name": name, "stateful": false})
	return err
}

// Restore implements sandbox.Runtime. The instance is stopped, rolled back
// to the snapshot and booted again, so runtime state (processes, tmpfs) is
// rebuilt by the scenario's own systemd units exactly as after setup.
func (r *Runtime) Restore(ctx context.Context, ref sandbox.Ref, name string) error {
	p := "/1.0/instances/" + url.PathEscape(ref.Name)
	if _, err := r.async(ctx, http.MethodPut, p+"/state", map[string]any{"action": "stop", "force": true, "timeout": 30}); err != nil && !isNotFound(err) {
		_ = err // already stopped
	}
	if _, err := r.async(ctx, http.MethodPut, p, map[string]any{"restore": name}); err != nil {
		return fmt.Errorf("restore snapshot: %w", err)
	}
	if _, err := r.async(ctx, http.MethodPut, p+"/state", map[string]any{"action": "start", "timeout": 60}); err != nil {
		return fmt.Errorf("start after restore: %w", err)
	}
	return r.waitReady(ctx, ref)
}

// Destroy implements sandbox.Runtime.
func (r *Runtime) Destroy(ctx context.Context, ref sandbox.Ref) error {
	p := "/1.0/instances/" + url.PathEscape(ref.Name)
	if _, err := r.async(ctx, http.MethodPut, p+"/state", map[string]any{"action": "stop", "force": true, "timeout": 30}); err != nil && !isNotFound(err) {
		// A stopped instance returns an error here; deletion below decides.
		_ = err
	}
	if _, err := r.async(ctx, http.MethodDelete, p, nil); err != nil && !isNotFound(err) {
		return err
	}
	return nil
}

// List implements sandbox.Runtime.
func (r *Runtime) List(ctx context.Context) ([]sandbox.Ref, error) {
	resp, err := r.call(ctx, http.MethodGet, "/1.0/instances", url.Values{"recursion": {"1"}}, nil)
	if err != nil {
		return nil, err
	}
	var list []struct {
		Name   string            `json:"name"`
		Status string            `json:"status"`
		Config map[string]string `json:"config"`
	}
	if err := json.Unmarshal(resp.Metadata, &list); err != nil {
		return nil, err
	}
	var out []sandbox.Ref
	for _, i := range list {
		if i.Config[cfgApp] == sandbox.AppName {
			out = append(out, sandbox.Ref{Name: i.Name, SessionID: i.Config[cfgSession], Running: i.Status == "Running"})
		}
	}
	return out, nil
}

// Ping implements sandbox.Runtime.
func (r *Runtime) Ping(ctx context.Context) error {
	_, err := r.call(ctx, http.MethodGet, "/1.0", nil, nil)
	return err
}
