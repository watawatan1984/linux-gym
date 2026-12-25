package unit_test

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/infrastructure/dockerapi"
)

// TestCheckDrillImage: a server that still runs the image of the version
// before git, curl and ssh were added is told to rebuild it.
func TestCheckDrillImage(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "d.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	labels := map[string]string{"new": `{"io.linuxgym.drill-tools":"2"}`, "newer": `{"io.linuxgym.drill-tools":"3"}`, "old": `{"io.linuxgym.image":"drill"}`, "none": "null"}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSuffix(r.URL.Path[strings.LastIndex(r.URL.Path, "images/")+7:], "/json")
		if l, ok := labels[name]; ok {
			_, _ = w.Write([]byte(`{"Config":{"Labels":` + l + `}}`))
			return
		}
		http.Error(w, `{"message":"No such image"}`, http.StatusNotFound)
	})}
	go func() { _ = srv.Serve(l) }()
	t.Cleanup(func() { srv.Close() })
	c := dockerapi.NewClient(sock)
	for name, want := range map[string]string{"new": "", "newer": "", "old": "too old", "none": "too old", "gone": "not present"} {
		err := c.CheckDrillImage(context.Background(), name)
		if (err == nil) != (want == "") || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
}

func TestDrillImageLabelMatchesTheCode(t *testing.T) {
	b, err := os.ReadFile("../../images/drill/Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	if want := `io.linuxgym.drill-tools="` + strconv.Itoa(dockerapi.DrillToolsVersion) + `"`; !strings.Contains(string(b), want) {
		t.Errorf("images/drill/Dockerfile does not set %s", want)
	}
}
