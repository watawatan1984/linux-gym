// Package config loads and validates runtime configuration from LINUXGYM_*
// environment variables. Invalid configuration is a startup error: the
// service never runs with a half-understood config.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the static binary must not depend on host zoneinfo
)

// Config is the validated configuration.
type Config struct {
	Listen        string
	MetricsListen string
	PublicOrigin  *url.URL
	InsecureDev   bool
	TrustProxy    bool

	DBPath      string
	ContentsDir string
	BackupDir   string

	DockerSocket string
	DrillImage   string
	DrillMemory  int64
	DrillCPUs    float64
	DrillPids    int64

	IncusEnabled               bool
	IncusSocket                string
	IncusProject               string
	IncusStoragePool           string
	AllowPrivilegedScenarios   bool
	ScenarioRootDiskBytes      int64
	LoopPoolStart, LoopPoolEnd int
	LoopDevicePattern          string
	SysfsRoot                  string

	SessionIdleTimeout time.Duration
	SessionMaxLifetime time.Duration
	MaxActiveSessions  int
	ReaperInterval     time.Duration

	AuthIdleTTL     time.Duration
	AuthAbsoluteTTL time.Duration
	LoginMaxFails   int
	LoginFailWindow time.Duration

	Location       *time.Location
	LogLevel       string
	AuditRetention time.Duration
}

type env struct {
	get  func(string) string
	errs []string
}

func (e *env) str(key, def string) string {
	if v := strings.TrimSpace(e.get(key)); v != "" {
		return v
	}
	return def
}

func (e *env) boolean(key string, def bool) bool {
	v := e.get(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		e.errs = append(e.errs, fmt.Sprintf("%s: not a boolean: %q", key, v))
	}
	return b
}

func (e *env) integer(key string, def, min, max int) int {
	v := e.get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		e.errs = append(e.errs, fmt.Sprintf("%s: must be an integer in [%d,%d], got %q", key, min, max, v))
	}
	return n
}

func (e *env) duration(key string, def, min, max time.Duration) time.Duration {
	v := e.get(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < min || d > max {
		e.errs = append(e.errs, fmt.Sprintf("%s: must be a duration in [%s,%s], got %q", key, min, max, v))
	}
	return d
}

func (e *env) bytes(key string, def, min, max int64) int64 {
	v := e.get(key)
	if v == "" {
		return def
	}
	n, err := ParseBytes(v)
	if err != nil || n < min || n > max {
		e.errs = append(e.errs, fmt.Sprintf("%s: must be a size in [%d,%d] bytes (e.g. 256MiB), got %q", key, min, max, v))
	}
	return n
}

// ParseBytes parses "256MiB", "1GiB", "512M", "1024".
func ParseBytes(s string) (int64, error) {
	s = strings.TrimSpace(s)
	units := []struct {
		suffix string
		mult   int64
	}{{"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}, {"G", 1 << 30}, {"M", 1 << 20}, {"K", 1 << 10}, {"B", 1}}
	mult := int64(1)
	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			mult = u.mult
			s = strings.TrimSuffix(s, u.suffix)
			break
		}
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid size %q", s)
	}
	return n * mult, nil
}

// Load reads configuration using getenv (os.Getenv in production).
func Load(getenv func(string) string) (*Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	e := &env{get: getenv}
	c := &Config{}
	c.Listen = e.str("LINUXGYM_LISTEN", "127.0.0.1:8080")
	c.MetricsListen = e.str("LINUXGYM_METRICS_LISTEN", "127.0.0.1:9464")
	if c.MetricsListen == "off" {
		c.MetricsListen = ""
	}
	c.InsecureDev = e.boolean("LINUXGYM_INSECURE_DEV", false)
	c.TrustProxy = e.boolean("LINUXGYM_TRUST_PROXY_HEADERS", false)
	origin := e.str("LINUXGYM_PUBLIC_ORIGIN", "")
	c.DBPath = e.str("LINUXGYM_DB_PATH", "/var/lib/linuxgym/linuxgym.db")
	c.ContentsDir = e.str("LINUXGYM_CONTENTS_DIR", "/opt/linuxgym/contents")
	c.BackupDir = e.str("LINUXGYM_BACKUP_DIR", "/var/backups/linuxgym")
	c.DockerSocket = e.str("LINUXGYM_DOCKER_SOCKET", "/var/run/docker.sock")
	c.DrillImage = e.str("LINUXGYM_DRILL_IMAGE", "")
	c.DrillMemory = e.bytes("LINUXGYM_DRILL_MEMORY", 256<<20, 64<<20, 4<<30)
	cpus := e.str("LINUXGYM_DRILL_CPUS", "1.0")
	if f, err := strconv.ParseFloat(cpus, 64); err != nil || f <= 0 || f > 8 {
		e.errs = append(e.errs, fmt.Sprintf("LINUXGYM_DRILL_CPUS: must be in (0,8], got %q", cpus))
	} else {
		c.DrillCPUs = f
	}
	c.DrillPids = int64(e.integer("LINUXGYM_DRILL_PIDS", 128, 32, 4096))

	c.IncusEnabled = e.boolean("LINUXGYM_INCUS_ENABLED", false)
	c.IncusSocket = e.str("LINUXGYM_INCUS_SOCKET", "/var/lib/incus/unix.socket")
	c.IncusProject = e.str("LINUXGYM_INCUS_PROJECT", "linuxgym")
	c.IncusStoragePool = e.str("LINUXGYM_INCUS_STORAGE_POOL", "default")
	c.AllowPrivilegedScenarios = e.boolean("LINUXGYM_ALLOW_PRIVILEGED_SCENARIOS", false)
	c.ScenarioRootDiskBytes = e.bytes("LINUXGYM_SCENARIO_ROOT_DISK", 4<<30, 1<<30, 64<<30)
	c.LoopPoolStart = e.integer("LINUXGYM_LOOP_POOL_START", 10, 0, 255)
	c.LoopPoolEnd = e.integer("LINUXGYM_LOOP_POOL_END", 19, 0, 255)
	c.LoopDevicePattern = e.str("LINUXGYM_LOOP_DEVICE_PATTERN", "/dev/loop%d")
	c.SysfsRoot = e.str("LINUXGYM_SYSFS_ROOT", "/sys")

	c.SessionIdleTimeout = e.duration("LINUXGYM_SESSION_IDLE_TIMEOUT", 30*time.Minute, time.Minute, 24*time.Hour)
	c.SessionMaxLifetime = e.duration("LINUXGYM_SESSION_MAX_LIFETIME", 4*time.Hour, 10*time.Minute, 72*time.Hour)
	c.MaxActiveSessions = e.integer("LINUXGYM_MAX_ACTIVE_SESSIONS", 2, 1, 64)
	c.ReaperInterval = e.duration("LINUXGYM_REAPER_INTERVAL", time.Minute, 5*time.Second, time.Hour)

	c.AuthIdleTTL = e.duration("LINUXGYM_AUTH_IDLE_TTL", 12*time.Hour, 5*time.Minute, 30*24*time.Hour)
	c.AuthAbsoluteTTL = e.duration("LINUXGYM_AUTH_ABSOLUTE_TTL", 7*24*time.Hour, time.Hour, 90*24*time.Hour)
	c.LoginMaxFails = e.integer("LINUXGYM_LOGIN_MAX_FAILS", 5, 1, 100)
	c.LoginFailWindow = e.duration("LINUXGYM_LOGIN_FAIL_WINDOW", 15*time.Minute, time.Minute, 24*time.Hour)
	c.AuditRetention = e.duration("LINUXGYM_AUDIT_RETENTION", 400*24*time.Hour, 24*time.Hour, 3650*24*time.Hour)

	tz := e.str("LINUXGYM_TIMEZONE", "Asia/Tokyo")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		e.errs = append(e.errs, fmt.Sprintf("LINUXGYM_TIMEZONE: %v", err))
	}
	c.Location = loc
	c.LogLevel = strings.ToLower(e.str("LINUXGYM_LOG_LEVEL", "info"))
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		e.errs = append(e.errs, fmt.Sprintf("LINUXGYM_LOG_LEVEL: unknown level %q", c.LogLevel))
	}

	if origin == "" {
		e.errs = append(e.errs, "LINUXGYM_PUBLIC_ORIGIN is required (e.g. https://dojo.example.ts.net)")
	} else if u, err := url.Parse(origin); err != nil || u.Host == "" || u.Path != "" && u.Path != "/" || u.RawQuery != "" {
		e.errs = append(e.errs, fmt.Sprintf("LINUXGYM_PUBLIC_ORIGIN: must be scheme://host[:port], got %q", origin))
	} else {
		u.Path = ""
		c.PublicOrigin = u
		if u.Scheme != "https" {
			host := u.Hostname()
			if !(c.InsecureDev && (host == "localhost" || net.ParseIP(host).IsLoopback())) {
				e.errs = append(e.errs, "LINUXGYM_PUBLIC_ORIGIN must be https (plain http is only allowed for localhost with LINUXGYM_INSECURE_DEV=true)")
			}
		}
	}
	if c.DrillImage == "" {
		e.errs = append(e.errs, "LINUXGYM_DRILL_IMAGE is required (pin it by digest in production)")
	}
	if c.LoopPoolEnd < c.LoopPoolStart {
		e.errs = append(e.errs, "LINUXGYM_LOOP_POOL_END must be >= LINUXGYM_LOOP_POOL_START")
	}
	if strings.Count(c.LoopDevicePattern, "%d") != 1 {
		e.errs = append(e.errs, "LINUXGYM_LOOP_DEVICE_PATTERN must contain exactly one %d")
	}
	if c.SessionMaxLifetime < c.SessionIdleTimeout {
		e.errs = append(e.errs, "LINUXGYM_SESSION_MAX_LIFETIME must be >= LINUXGYM_SESSION_IDLE_TIMEOUT")
	}
	if c.AuthAbsoluteTTL < c.AuthIdleTTL {
		e.errs = append(e.errs, "LINUXGYM_AUTH_ABSOLUTE_TTL must be >= LINUXGYM_AUTH_IDLE_TTL")
	}
	if _, _, err := net.SplitHostPort(c.Listen); err != nil {
		e.errs = append(e.errs, fmt.Sprintf("LINUXGYM_LISTEN: %v", err))
	}
	if len(e.errs) > 0 {
		return nil, errors.New("invalid configuration:\n  - " + strings.Join(e.errs, "\n  - "))
	}
	return c, nil
}

// Warnings returns non-fatal configuration concerns for the startup log
// and `linuxgym doctor`.
func (c *Config) Warnings() []string {
	var w []string
	if !strings.Contains(c.DrillImage, "@sha256:") {
		w = append(w, "LINUXGYM_DRILL_IMAGE is not pinned by digest; builds are not reproducible")
	}
	if host, _, _ := net.SplitHostPort(c.Listen); host == "" || host == "0.0.0.0" || host == "::" {
		w = append(w, "LINUXGYM_LISTEN binds all interfaces; bind to 127.0.0.1 and publish through tailscale serve / a reverse proxy")
	}
	if c.AllowPrivilegedScenarios {
		w = append(w, "privileged scenarios are ENABLED: container root equals host root for NAS labs (see ADR-0005)")
	}
	if c.InsecureDev {
		w = append(w, "LINUXGYM_INSECURE_DEV is enabled; never use it outside local development")
	}
	return w
}

// LoopIndexes returns the configured loop pool indexes in order.
func (c *Config) LoopIndexes() []int {
	var out []int
	for i := c.LoopPoolStart; i <= c.LoopPoolEnd; i++ {
		out = append(out, i)
	}
	return out
}
