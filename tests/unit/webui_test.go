package unit_test

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/web"
)

// Budgets for the first page load (gzip bytes): the JavaScript and CSS a
// browser fetches before it can draw the sign-in page or the dashboard.
// The terminal (xterm.js) must not be part of it. See docs/ui/design-system.md.
const (
	initialJSBudget  = 100 * 1024
	initialCSSBudget = 10 * 1024
)

// TestBuiltUI checks the production build embedded in the binary. It needs
// `make web-build` first (the UI workflow runs it); it is skipped otherwise.
func TestBuiltUI(t *testing.T) {
	ui := web.App()
	if ui == nil {
		t.Skip("web UI not built (make web-build)")
	}
	index, err := fs.ReadFile(ui, "index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(index)

	// CSP is script-src 'self': no inline script may be needed.
	for _, m := range regexp.MustCompile(`(?s)<script\b([^>]*)>(.*?)</script>`).FindAllStringSubmatch(html, -1) {
		if !strings.Contains(m[1], "src=") || strings.TrimSpace(m[2]) != "" {
			t.Errorf("inline script in index.html: %q", m[0])
		}
	}
	for _, want := range []string{`lang="ja"`, `name="viewport"`, `media="(prefers-color-scheme: light)"`, `media="(prefers-color-scheme: dark)"`} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html lacks %s", want)
		}
	}

	refs := regexp.MustCompile(`(?:src|href)="/(assets/[^"]+)"`).FindAllStringSubmatch(html, -1)
	var js, css int
	for _, r := range refs {
		p := r[1]
		if strings.Contains(p, "terminal") || strings.Contains(p, "xterm") || strings.Contains(p, "webgl") {
			t.Errorf("first load fetches the terminal: %s", p)
		}
		data, err := fs.ReadFile(ui, p)
		if err != nil {
			t.Fatalf("index.html refers to a missing asset: %s", p)
		}
		switch {
		case strings.HasSuffix(p, ".js"):
			js += gz(t, data)
		case strings.HasSuffix(p, ".css"):
			css += gz(t, data)
		}
	}
	if js == 0 || css == 0 {
		t.Fatalf("no script or stylesheet found in index.html: js=%d css=%d", js, css)
	}
	if js > initialJSBudget {
		t.Errorf("first-load JavaScript is %d gzip bytes, budget %d", js, initialJSBudget)
	}
	if css > initialCSSBudget {
		t.Errorf("first-load CSS is %d gzip bytes, budget %d", css, initialCSSBudget)
	}
	t.Logf("first load: JS %d B, CSS %d B (gzip)", js, css)

	// The terminal is still shipped, as its own chunk.
	entries, _ := fs.ReadDir(ui, "assets")
	found := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "terminal-") && strings.HasSuffix(e.Name(), ".js") {
			found = true
		}
	}
	if !found {
		t.Error("no terminal-*.js chunk in assets")
	}
}

func gz(t *testing.T, b []byte) int {
	t.Helper()
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if _, err := w.Write(b); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Len()
}
