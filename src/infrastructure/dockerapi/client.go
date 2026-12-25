// Package dockerapi is a deliberately small Docker Engine API client and the
// Docker sandbox backend. It speaks the versioned REST API over the local
// unix socket so the project does not depend on the (pre-1.0) moby client
// modules. Only the handful of endpoints the backend needs are implemented.
package dockerapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// APIVersion is pinned. 1.44 is the minimum supported by Docker Engine 29 and
// is available since Engine 25, so the client works across current releases.
const APIVersion = "v1.44"

// Client talks to dockerd over a unix socket.
type Client struct {
	socket string
	http   *http.Client
}

// APIError is a non-2xx response from the daemon.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("docker api: %d: %s", e.Status, e.Message) }

// IsNotFound reports whether err is a 404 from the daemon.
func IsNotFound(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == http.StatusNotFound
}

// NewClient returns a client for the given unix socket path.
func NewClient(socket string) *Client {
	c := &Client{socket: socket}
	c.http = &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return c.dial(ctx)
			},
			MaxIdleConns:          8,
			IdleConnTimeout:       30 * time.Second,
			DisableCompression:    true,
			ResponseHeaderTimeout: 2 * time.Minute,
		},
	}
	return c
}

func (c *Client) dial(ctx context.Context) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "unix", c.socket)
}

func (c *Client) url(path string, q url.Values) string {
	u := "http://docker/" + APIVersion + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url(path, q), rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("docker %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	return decode(resp, out)
}

func decode(resp *http.Response, out any) error {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		var m struct {
			Message string `json:"message"`
		}
		msg := strings.TrimSpace(string(b))
		if json.Unmarshal(b, &m) == nil && m.Message != "" {
			msg = m.Message
		}
		return &APIError{Status: resp.StatusCode, Message: msg}
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

// Ping checks the daemon is reachable.
func (c *Client) Ping(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, "/_ping", nil, nil, nil)
}

// HostConfig is the subset of HostConfig the backend sets.
type HostConfig struct {
	NetworkMode    string            `json:"NetworkMode"`
	Memory         int64             `json:"Memory"`
	MemorySwap     int64             `json:"MemorySwap"`
	NanoCpus       int64             `json:"NanoCpus"`
	PidsLimit      *int64            `json:"PidsLimit,omitempty"`
	CapDrop        []string          `json:"CapDrop"`
	CapAdd         []string          `json:"CapAdd"`
	ReadonlyRootfs bool              `json:"ReadonlyRootfs"`
	Tmpfs          map[string]string `json:"Tmpfs,omitempty"`
	Init           *bool             `json:"Init,omitempty"`
	LogConfig      struct {
		Type string `json:"Type"`
	} `json:"LogConfig"`
	SecurityOpt   []string `json:"SecurityOpt,omitempty"`
	Privileged    bool     `json:"Privileged"`
	OomScoreAdj   int      `json:"OomScoreAdj"`
	RestartPolicy struct {
		Name string `json:"Name"`
	} `json:"RestartPolicy"`
	Ulimits []Ulimit `json:"Ulimits,omitempty"`
}

// Ulimit is a resource limit.
type Ulimit struct {
	Name string `json:"Name"`
	Soft int64  `json:"Soft"`
	Hard int64  `json:"Hard"`
}

// ContainerConfig is the create request body.
type ContainerConfig struct {
	Image           string            `json:"Image"`
	Cmd             []string          `json:"Cmd"`
	Hostname        string            `json:"Hostname"`
	WorkingDir      string            `json:"WorkingDir"`
	User            string            `json:"User"`
	Labels          map[string]string `json:"Labels"`
	NetworkDisabled bool              `json:"NetworkDisabled"`
	Env             []string          `json:"Env,omitempty"`
	HostConfig      HostConfig        `json:"HostConfig"`
}

// CreateContainer creates a container and returns its id.
func (c *Client) CreateContainer(ctx context.Context, name string, cfg ContainerConfig) (string, error) {
	var out struct {
		ID string `json:"Id"`
	}
	err := c.do(ctx, http.MethodPost, "/containers/create", url.Values{"name": {name}}, cfg, &out)
	return out.ID, err
}

// StartContainer starts a created container.
func (c *Client) StartContainer(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, "/containers/"+url.PathEscape(id)+"/start", nil, nil, nil)
}

// RemoveContainer force-removes a container and its anonymous volumes.
func (c *Client) RemoveContainer(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/containers/"+url.PathEscape(id), url.Values{"force": {"true"}, "v": {"true"}}, nil, nil)
}

// ContainerSummary is one entry of the container list.
type ContainerSummary struct {
	ID     string            `json:"Id"`
	Names  []string          `json:"Names"`
	Labels map[string]string `json:"Labels"`
	State  string            `json:"State"`
}

// ListContainers lists all containers having label key=value.
func (c *Client) ListContainers(ctx context.Context, labelKey, labelValue string) ([]ContainerSummary, error) {
	f, _ := json.Marshal(map[string][]string{"label": {labelKey + "=" + labelValue}})
	var out []ContainerSummary
	err := c.do(ctx, http.MethodGet, "/containers/json", url.Values{"all": {"true"}, "filters": {string(f)}}, nil, &out)
	return out, err
}

// ContainerState is the subset of inspect output we use.
type ContainerState struct {
	State struct {
		Running bool   `json:"Running"`
		Status  string `json:"Status"`
	} `json:"State"`
}

// InspectContainer returns container state.
func (c *Client) InspectContainer(ctx context.Context, id string) (ContainerState, error) {
	var out ContainerState
	err := c.do(ctx, http.MethodGet, "/containers/"+url.PathEscape(id)+"/json", nil, nil, &out)
	return out, err
}

// ExecConfig is the exec create body.
type ExecConfig struct {
	AttachStdin  bool     `json:"AttachStdin"`
	AttachStdout bool     `json:"AttachStdout"`
	AttachStderr bool     `json:"AttachStderr"`
	Tty          bool     `json:"Tty"`
	Cmd          []string `json:"Cmd"`
	User         string   `json:"User,omitempty"`
	WorkingDir   string   `json:"WorkingDir,omitempty"`
	Env          []string `json:"Env,omitempty"`
	ConsoleSize  []uint   `json:"ConsoleSize,omitempty"`
}

// CreateExec creates an exec instance.
func (c *Client) CreateExec(ctx context.Context, container string, cfg ExecConfig) (string, error) {
	var out struct {
		ID string `json:"Id"`
	}
	err := c.do(ctx, http.MethodPost, "/containers/"+url.PathEscape(container)+"/exec", nil, cfg, &out)
	return out.ID, err
}

// ExecInspect is the subset of exec inspect output we use.
type ExecInspect struct {
	Running  bool `json:"Running"`
	ExitCode int  `json:"ExitCode"`
	Pid      int  `json:"Pid"`
}

// InspectExec returns exec state.
func (c *Client) InspectExec(ctx context.Context, id string) (ExecInspect, error) {
	var out ExecInspect
	err := c.do(ctx, http.MethodGet, "/exec/"+url.PathEscape(id)+"/json", nil, nil, &out)
	return out, err
}

// ResizeExec resizes an exec TTY.
func (c *Client) ResizeExec(ctx context.Context, id string, cols, rows uint16) error {
	q := url.Values{"h": {fmt.Sprint(rows)}, "w": {fmt.Sprint(cols)}}
	return c.do(ctx, http.MethodPost, "/exec/"+url.PathEscape(id)+"/resize", q, nil, nil)
}

// HijackedConn is a raw bidirectional stream to an exec process.
type HijackedConn struct {
	net.Conn
	r    *bufio.Reader
	stop func() bool
}

// Read reads from the buffered reader so bytes read with the HTTP response
// are not lost.
func (h *HijackedConn) Read(p []byte) (int, error) { return h.r.Read(p) }

// CloseWrite half-closes the stream, signalling EOF on the process stdin.
func (h *HijackedConn) CloseWrite() error {
	if cw, ok := h.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

// Close closes the connection.
func (h *HijackedConn) Close() error {
	if h.stop != nil {
		h.stop()
	}
	return h.Conn.Close()
}

// StartExec starts an exec and hijacks the connection. The returned stream
// is raw for TTY execs and multiplexed (see Demux) otherwise. The connection
// is closed when ctx is cancelled.
func (c *Client) StartExec(ctx context.Context, id string, tty bool) (*HijackedConn, error) {
	conn, err := c.dial(ctx)
	if err != nil {
		return nil, err
	}
	body, _ := json.Marshal(map[string]any{"Detach": false, "Tty": tty})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url("/exec/"+url.PathEscape(id)+"/start", nil), bytes.NewReader(body))
	if err != nil {
		conn.Close()
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "tcp")
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	if err := req.Write(conn); err != nil {
		conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("docker exec start: %w", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols && resp.StatusCode != http.StatusOK {
		defer conn.Close()
		return nil, decode(resp, nil)
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	return &HijackedConn{Conn: conn, r: br, stop: stop}, nil
}

// Demux reads a multiplexed exec stream, writing stdout and stderr frames
// into w (combined) up to limit bytes. It returns whether output was
// truncated. Excess output is drained and discarded so the process is not
// blocked on a full pipe.
func Demux(r io.Reader, w *bytes.Buffer, limit int) (truncated bool, err error) {
	var hdr [8]byte
	for {
		if _, err := io.ReadFull(r, hdr[:]); err != nil {
			if errors.Is(err, io.EOF) {
				return truncated, nil
			}
			return truncated, err
		}
		n := int64(binary.BigEndian.Uint32(hdr[4:8]))
		room := int64(limit - w.Len())
		if room < 0 {
			room = 0
		}
		take := n
		if take > room {
			take = room
			truncated = true
		}
		if _, err := io.CopyN(w, r, take); err != nil {
			return truncated, err
		}
		if rest := n - take; rest > 0 {
			if _, err := io.CopyN(io.Discard, r, rest); err != nil {
				return truncated, err
			}
		}
	}
}

// Info is the subset of /info used by `linuxgym doctor`.
type Info struct {
	ServerVersion   string   `json:"ServerVersion"`
	SecurityOptions []string `json:"SecurityOptions"`
	CgroupVersion   string   `json:"CgroupVersion"`
}

// Info returns daemon information.
func (c *Client) Info(ctx context.Context) (Info, error) {
	var out Info
	err := c.do(ctx, http.MethodGet, "/info", nil, nil, &out)
	return out, err
}

// DrillToolsVersion is the version of the tool set the shipped drills need.
// images/drill/Dockerfile states what an image has in the label
// io.linuxgym.drill-tools; raise both when drills need another package.
const DrillToolsVersion = 2

const drillToolsLabel = "io.linuxgym.drill-tools"

// CheckDrillImage reports whether the image exists and has the tools the
// shipped drills need (git, curl, ssh and so on).
func (c *Client) CheckDrillImage(ctx context.Context, ref string) error {
	var out struct {
		Config struct {
			Labels map[string]string `json:"Labels"`
		} `json:"Config"`
	}
	if err := c.do(ctx, http.MethodGet, "/images/"+url.PathEscape(ref)+"/json", nil, nil, &out); err != nil {
		return fmt.Errorf("drill image %s is not present: %w", ref, err)
	}
	if have, _ := strconv.Atoi(out.Config.Labels[drillToolsLabel]); have < DrillToolsVersion {
		return fmt.Errorf("drill image %s is too old for the shipped drills (tools version %d, need %d): run make image-drill and update LINUXGYM_DRILL_IMAGE", ref, have, DrillToolsVersion)
	}
	return nil
}
