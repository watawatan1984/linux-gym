package unit_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/watawatan1984/linux-gym/src/domain/sandbox"
	"github.com/watawatan1984/linux-gym/src/infrastructure/incusapi"
)

// fakeIncus implements just enough of the Incus REST API (as documented)
// to exercise the client: async operations, exec websockets, snapshots.
type fakeIncus struct {
	mu        sync.Mutex
	instances map[string]map[string]any
	requests  []string
	bodies    map[string]map[string]any
	lastStdin string
	omitExit  bool
	srv       *httptest.Server
}

func newFakeIncus(t *testing.T) *fakeIncus {
	f := &fakeIncus{instances: map[string]map[string]any{}, bodies: map[string]map[string]any{}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.srv.Close)
	return f
}

func reply(w http.ResponseWriter, v map[string]any) { _ = json.NewEncoder(w).Encode(v) }

func asyncOp(w http.ResponseWriter, id string, md any) {
	w.WriteHeader(http.StatusAccepted)
	reply(w, map[string]any{"type": "async", "operation": "/1.0/operations/" + id, "metadata": map[string]any{"id": id, "metadata": md}})
}

func (f *fakeIncus) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := r.URL.Path
	f.requests = append(f.requests, r.Method+" "+p+" project="+r.URL.Query().Get("project"))
	var body map[string]any
	if r.Body != nil {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		f.bodies[r.Method+" "+p] = body
	}
	switch {
	case p == "/1.0":
		reply(w, map[string]any{"type": "sync", "metadata": map[string]any{}})
	case r.Method == "POST" && p == "/1.0/instances":
		f.instances[body["name"].(string)] = body
		asyncOp(w, "op-create", nil)
	case r.Method == "GET" && p == "/1.0/instances":
		var list []map[string]any
		for name, b := range f.instances {
			list = append(list, map[string]any{"name": name, "status": "Running", "config": b["config"]})
		}
		list = append(list, map[string]any{"name": "foreign", "config": map[string]string{}})
		reply(w, map[string]any{"type": "sync", "metadata": list})
	case strings.HasSuffix(p, "/state") && r.Method == "PUT":
		asyncOp(w, "op-state", nil)
	case strings.HasSuffix(p, "/exec"):
		interactive, _ := body["interactive"].(bool)
		fds := map[string]string{"0": "s0", "1": "s1", "2": "s2", "control": "sc"}
		if interactive {
			fds = map[string]string{"0": "s0", "control": "sc"}
		}
		asyncOp(w, "op-exec", map[string]any{"fds": fds})
	case strings.HasPrefix(p, "/1.0/operations/op-exec/websocket"):
		f.mu.Unlock()
		f.serveWS(w, r)
		f.mu.Lock()
	case strings.HasSuffix(p, "/wait"):
		md := map[string]any{}
		if strings.Contains(p, "op-exec") && !f.omitExit {
			md["return"] = 7
			if cmd, _ := f.bodies["POST /1.0/instances/lg-b/exec"]["command"].([]any); len(cmd) > 0 && strings.Contains(strings.Join(toStrings(cmd), " "), "is-system-running") {
				md["return"] = 0
			}
		}
		reply(w, map[string]any{"type": "sync", "metadata": map[string]any{"id": "x", "status": "Success", "status_code": 200, "metadata": md}})
	case r.Method == "DELETE" && strings.HasPrefix(p, "/1.0/instances/"):
		name := strings.TrimPrefix(p, "/1.0/instances/")
		if _, ok := f.instances[name]; !ok {
			w.WriteHeader(404)
			reply(w, map[string]any{"type": "error", "error_code": 404, "error": "not found"})
			return
		}
		delete(f.instances, name)
		asyncOp(w, "op-del", nil)
	case strings.HasSuffix(p, "/snapshots") || (r.Method == "PUT" && strings.HasPrefix(p, "/1.0/instances/")):
		asyncOp(w, "op-snap", nil)
	default:
		w.WriteHeader(404)
		reply(w, map[string]any{"type": "error", "error_code": 404, "error": "unhandled " + p})
	}
}

func (f *fakeIncus) serveWS(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	ctx := r.Context()
	switch r.URL.Query().Get("secret") {
	case "s0":
		var in strings.Builder
		for {
			_, b, err := c.Read(ctx)
			if err != nil {
				break
			}
			in.Write(b)
		}
		f.mu.Lock()
		f.lastStdin = in.String()
		f.mu.Unlock()
	case "s1":
		_ = c.Write(ctx, websocket.MessageBinary, []byte("out:"))
		time.Sleep(20 * time.Millisecond)
		_ = c.Write(ctx, websocket.MessageBinary, []byte("done"))
		c.Close(websocket.StatusNormalClosure, "")
	case "s2":
		c.Close(websocket.StatusNormalClosure, "")
	case "sc":
		for {
			if _, _, err := c.Read(ctx); err != nil {
				return
			}
		}
	}
}

func TestIncusInstanceRequest(t *testing.T) {
	rt := incusapi.NewWithClient(http.DefaultClient, "http://x", "linuxgym", "default")
	spec := sandbox.Spec{Name: "lg-a", SessionID: "sid", Image: "dojo-ubuntu-2404", MemoryBytes: 512 << 20, CPUs: 1.5, PidsLimit: 256, DiskBytes: 4 << 30}
	req, err := rt.InstanceRequest(spec)
	if err != nil {
		t.Fatal(err)
	}
	cfg := req["config"].(map[string]string)
	if cfg["limits.memory"] != "512MiB" || cfg["limits.cpu"] != "2" || cfg["limits.processes"] != "256" || cfg["security.privileged"] != "false" ||
		cfg["security.nesting"] != "false" || cfg["user.io.linuxgym.session"] != "sid" || cfg["limits.memory.swap"] != "false" {
		t.Fatalf("config: %v", cfg)
	}
	if p := req["profiles"].([]string); len(p) != 0 {
		t.Fatal("profiles must be empty (no NIC)")
	}
	if _, ok := cfg["raw.lxc"]; ok {
		t.Fatal("raw.lxc must not be set for ordinary scenarios")
	}
	devs := req["devices"].(map[string]map[string]string)
	if devs["root"]["size"] != "4096MiB" || len(devs) != 1 {
		t.Fatalf("devices: %v", devs)
	}
	spec.Privileged = true
	if _, err := rt.InstanceRequest(spec); err == nil {
		t.Fatal("privileged must be refused unless allowed")
	}
	rt.AllowPrivileged = true
	spec.BlockDevices = []sandbox.BlockDevice{{HostPath: "/dev/loop10", GuestPath: "/dev/xvda"}}
	req, err = rt.InstanceRequest(spec)
	if err != nil {
		t.Fatal(err)
	}
	if d := req["devices"].(map[string]map[string]string)["disk0"]; d["type"] != "unix-block" || d["source"] != "/dev/loop10" {
		t.Fatalf("block device: %v", d)
	}
	if raw := req["config"].(map[string]string)["raw.lxc"]; raw != "lxc.cgroup2.devices.allow = b 9:* rwm" {
		t.Fatalf("NAS instances may open md devices (major 9) only: %q", raw)
	}
	if aa := req["config"].(map[string]string)["raw.apparmor"]; !strings.Contains(aa, "mount fstype=ext4 /dev/xvd* -> /**,") || strings.Contains(aa, "mount,") {
		t.Fatalf("NAS instances may mount ext4 from their own disks only: %q", aa)
	}
	spec.BlockDevices[0].HostPath = "../etc/shadow"
	if _, err := rt.InstanceRequest(spec); err == nil {
		t.Fatal("non-/dev block source must be refused")
	}
}

func TestIncusLifecycleAgainstProtocolFake(t *testing.T) {
	f := newFakeIncus(t)
	rt := incusapi.NewWithClient(f.srv.Client(), f.srv.URL, "linuxgym", "default")
	spec := sandbox.Spec{Name: "lg-b", SessionID: "sid", Image: "img", MemoryBytes: 512 << 20, CPUs: 1, PidsLimit: 64}
	ref, err := rt.Create(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	res, err := rt.Exec(ctx, ref, sandbox.ExecRequest{Cmd: []string{"bash", "-s"}, Stdin: []byte("echo hi"), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if res.ExitCode != 7 || string(res.Output) != "out:done" {
		t.Fatalf("exec result %+v %q", res, res.Output)
	}
	f.mu.Lock()
	stdin := f.lastStdin
	execBody := f.bodies["POST /1.0/instances/lg-b/exec"]
	f.mu.Unlock()
	if stdin != "echo hi" {
		t.Fatalf("stdin not delivered: %q", stdin)
	}
	cmd := execBody["command"].([]any)
	if cmd[0] != "/usr/bin/timeout" {
		t.Fatalf("timeout wrapper missing: %v", cmd)
	}
	refs, err := rt.List(ctx)
	if err != nil || len(refs) != 1 || refs[0].SessionID != "sid" || !refs[0].Running {
		t.Fatalf("list must only return our (running) instances: %v %v", refs, err)
	}
	if err := rt.Snapshot(ctx, ref, "broken-init"); err != nil {
		t.Fatal(err)
	}
	if err := rt.Restore(ctx, ref, "broken-init"); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	if f.bodies["PUT /1.0/instances/lg-b"]["restore"] != "broken-init" {
		t.Fatalf("restore body: %v", f.bodies["PUT /1.0/instances/lg-b"])
	}
	// Restore must boot the instance again after rolling back (stop ->
	// restore -> start) so the scenario's units rebuild the broken state.
	restoreAt, startAfter := -1, false
	for i, r := range f.requests {
		if strings.HasPrefix(r, "PUT /1.0/instances/lg-b ") {
			restoreAt = i
		}
		if restoreAt >= 0 && i > restoreAt && strings.HasPrefix(r, "PUT /1.0/instances/lg-b/state") {
			startAfter = true
		}
	}
	if restoreAt < 0 || !startAfter {
		t.Fatalf("restore must be followed by a start: %v", f.requests)
	}
	for _, r := range f.requests {
		if !strings.Contains(r, "/websocket") && !strings.HasSuffix(r, "project=linuxgym") {
			t.Errorf("request without project scoping: %s", r)
		}
	}
	f.mu.Unlock()
	if err := rt.Destroy(ctx, ref); err != nil {
		t.Fatal(err)
	}
	if err := rt.Destroy(ctx, ref); err != nil {
		t.Fatalf("destroying a missing instance must succeed: %v", err)
	}
}

func toStrings(v []any) []string {
	out := make([]string, len(v))
	for i, x := range v {
		out[i], _ = x.(string)
	}
	return out
}

func TestIncusExecRequiresExitStatus(t *testing.T) {
	f := newFakeIncus(t)
	f.mu.Lock()
	f.omitExit = true
	f.mu.Unlock()
	rt := incusapi.NewWithClient(f.srv.Client(), f.srv.URL, "linuxgym", "default")
	_, err := rt.Exec(ctx, sandbox.Ref{Name: "lg-b"}, sandbox.ExecRequest{Cmd: []string{"/usr/bin/true"}, Timeout: time.Second})
	if err == nil || !strings.Contains(err.Error(), "no exit status") {
		t.Fatalf("exec with unknown exit status returned %v", err)
	}
}
