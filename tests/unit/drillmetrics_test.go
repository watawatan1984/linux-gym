package unit_test

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/infrastructure/metrics"
)

// When a set start is slow in production, the two halves (container create
// and drill preparation) must be visible separately on /metrics.
func TestStartDrillSetRecordsCreateAndPrepareTimes(t *testing.T) {
	reg := metrics.New()
	e := newEnv(t, func(d *app.Deps) { d.Metrics = reg })
	if _, err := e.svc.StartDrillSet(context.Background(), e.user, "", ""); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body, _ := io.ReadAll(rec.Body)
	for _, want := range []string{
		`linuxgym_sandbox_create_seconds_count{runtime="docker"} 1`,
		"linuxgym_drill_prepare_seconds_count 1",
	} {
		if !strings.Contains(string(body), want) {
			t.Errorf("metrics missing %q", want)
		}
	}
}
