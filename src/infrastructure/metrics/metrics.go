// Package metrics is a minimal, dependency-free Prometheus text-format
// registry (counters, gauges, histograms with fixed buckets).
package metrics

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
)

var defaultBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60}

type series struct {
	labels  string
	value   float64
	buckets []uint64
	count   uint64
	sum     float64
}

type family struct {
	kind   string // counter | gauge | histogram
	help   string
	series map[string]*series
}

// Registry holds metric families.
type Registry struct {
	mu   sync.Mutex
	fams map[string]*family
}

// New returns an empty registry with process-level help texts registered.
func New() *Registry {
	r := &Registry{fams: map[string]*family{}}
	return r
}

// Describe sets the help text and type of a metric.
func (r *Registry) Describe(name, kind, help string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f := r.fam(name, kind)
	f.help = help
}

func (r *Registry) fam(name, kind string) *family {
	f, ok := r.fams[name]
	if !ok {
		f = &family{kind: kind, series: map[string]*series{}}
		r.fams[name] = f
	}
	return f
}

func labelString(kv []string) string {
	if len(kv) == 0 {
		return ""
	}
	parts := make([]string, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		v := strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`).Replace(kv[i+1])
		parts = append(parts, fmt.Sprintf(`%s="%s"`, kv[i], v))
	}
	sort.Strings(parts)
	return "{" + strings.Join(parts, ",") + "}"
}

func (f *family) get(labels string) *series {
	s, ok := f.series[labels]
	if !ok {
		s = &series{labels: labels}
		if f.kind == "histogram" {
			s.buckets = make([]uint64, len(defaultBuckets))
		}
		f.series[labels] = s
	}
	return s
}

// Inc increments a counter.
func (r *Registry) Inc(name string, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fam(name, "counter").get(labelString(labels)).value++
}

// SetGauge sets a gauge.
func (r *Registry) SetGauge(name string, v float64, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fam(name, "gauge").get(labelString(labels)).value = v
}

// Observe records a histogram observation in seconds.
func (r *Registry) Observe(name string, v float64, labels ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.fam(name, "histogram").get(labelString(labels))
	for i, b := range defaultBuckets {
		if v <= b {
			s.buckets[i]++
		}
	}
	s.count++
	s.sum += v
}

// WriteTo writes the text exposition format.
func (r *Registry) WriteTo(w io.Writer) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var b strings.Builder
	names := make([]string, 0, len(r.fams))
	for n := range r.fams {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		f := r.fams[n]
		if f.help != "" {
			fmt.Fprintf(&b, "# HELP %s %s\n", n, f.help)
		}
		fmt.Fprintf(&b, "# TYPE %s %s\n", n, f.kind)
		keys := make([]string, 0, len(f.series))
		for k := range f.series {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			s := f.series[k]
			if f.kind != "histogram" {
				fmt.Fprintf(&b, "%s%s %s\n", n, k, fmtFloat(s.value))
				continue
			}
			for i, ub := range defaultBuckets {
				fmt.Fprintf(&b, "%s_bucket%s %d\n", n, withLE(k, fmtFloat(ub)), s.buckets[i])
			}
			fmt.Fprintf(&b, "%s_bucket%s %d\n", n, withLE(k, "+Inf"), s.count)
			fmt.Fprintf(&b, "%s_sum%s %s\n", n, k, fmtFloat(s.sum))
			fmt.Fprintf(&b, "%s_count%s %d\n", n, k, s.count)
		}
	}
	nw, err := io.WriteString(w, b.String())
	return int64(nw), err
}

func withLE(labels, le string) string {
	if labels == "" {
		return `{le="` + le + `"}`
	}
	return labels[:len(labels)-1] + `,le="` + le + `"}`
}

func fmtFloat(v float64) string {
	if math.IsInf(v, 1) {
		return "+Inf"
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%g", v)
}

// Handler serves the registry. Process health gauges (goroutines, heap,
// open file descriptors) are refreshed on every scrape so leaks in a
// long-running service show up on a dashboard.
func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		r.collectProcess()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = r.WriteTo(w)
	})
}

func (r *Registry) collectProcess() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	r.Describe("go_goroutines", "gauge", "Number of goroutines that currently exist.")
	r.Describe("go_memstats_heap_alloc_bytes", "gauge", "Bytes of allocated heap objects.")
	r.Describe("process_open_fds", "gauge", "Number of open file descriptors.")
	r.SetGauge("go_goroutines", float64(runtime.NumGoroutine()))
	r.SetGauge("go_memstats_heap_alloc_bytes", float64(m.HeapAlloc))
	if ents, err := os.ReadDir("/proc/self/fd"); err == nil {
		r.SetGauge("process_open_fds", float64(len(ents)))
	}
}
