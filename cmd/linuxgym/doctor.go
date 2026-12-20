package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/infrastructure/config"
	"github.com/watawatan1984/linux-gym/src/infrastructure/dockerapi"
	"github.com/watawatan1984/linux-gym/src/infrastructure/incusapi"
	"github.com/watawatan1984/linux-gym/src/infrastructure/loopdev"
	"github.com/watawatan1984/linux-gym/src/infrastructure/sqlite"
)

type check struct {
	name  string
	level string // OK, WARN, FAIL
	msg   string
}

// doctor verifies host prerequisites. It exits non-zero on any FAIL so it
// can gate deployments (deploy/install.sh runs it).
func doctor() error {
	var out []check
	add := func(name, level, msg string) { out = append(out, check{name, level, msg}) }
	cfg, err := config.Load(nil)
	if err != nil {
		add("config", "FAIL", err.Error())
		return report(out)
	}
	add("config", "OK", "configuration is valid")
	for _, w := range cfg.Warnings() {
		add("config", "WARN", w)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if db, err := sqlite.Open(cfg.DBPath); err != nil {
		add("database", "FAIL", err.Error())
	} else {
		if err := sqlite.IntegrityCheck(ctx, db); err != nil {
			add("database", "FAIL", err.Error())
		} else {
			add("database", "OK", "integrity_check ok")
		}
		db.Close()
		if st, err := os.Stat(cfg.DBPath); err == nil && st.Mode().Perm()&0o077 != 0 {
			add("database", "WARN", fmt.Sprintf("%s is accessible by group/other (%o); expected 0600", cfg.DBPath, st.Mode().Perm()))
		}
	}
	if _, err := loadCatalog(cfg.ContentsDir); err != nil {
		add("contents", "FAIL", err.Error())
	} else {
		add("contents", "OK", "catalog is valid")
	}

	dc := dockerapi.NewClient(cfg.DockerSocket)
	if info, err := dc.Info(ctx); err != nil {
		add("docker", "FAIL", err.Error())
	} else {
		add("docker", "OK", "engine "+info.ServerVersion)
		opts := strings.Join(info.SecurityOptions, " ")
		if !strings.Contains(opts, "seccomp") {
			add("docker", "FAIL", "seccomp is not enabled in dockerd")
		}
		if !strings.Contains(opts, "apparmor") && !strings.Contains(opts, "selinux") {
			add("docker", "WARN", "neither AppArmor nor SELinux is active for containers")
		}
		if !strings.Contains(opts, "userns") && !strings.Contains(opts, "rootless") {
			add("docker", "WARN", "dockerd user-namespace remapping is off: container root maps to host root (ADR-0004 recommends userns-remap)")
		}
		if _, err := dc.ImageInspect(ctx, cfg.DrillImage); err != nil {
			add("docker", "FAIL", "drill image "+cfg.DrillImage+" is not present: "+err.Error())
		} else {
			add("docker", "OK", "drill image present")
		}
	}
	if cfg.IncusEnabled {
		rt := incusapi.New(cfg.IncusSocket, cfg.IncusProject, cfg.IncusStoragePool)
		if err := rt.Ping(ctx); err != nil {
			add("incus", "FAIL", err.Error())
		} else {
			add("incus", "OK", "reachable (project "+cfg.IncusProject+")")
		}
		if cfg.AllowPrivilegedScenarios {
			pool := &loopdev.Pool{Pattern: cfg.LoopDevicePattern, SysfsRoot: cfg.SysfsRoot}
			bad := 0
			for _, i := range cfg.LoopIndexes() {
				if err := pool.Check(i); err != nil {
					bad++
					add("loopdev", "WARN", err.Error())
				}
			}
			if bad == 0 {
				add("loopdev", "OK", fmt.Sprintf("%d loop devices ready", len(cfg.LoopIndexes())))
			}
			if b, err := os.ReadFile("/etc/mdadm/mdadm.conf"); err != nil || !strings.Contains(string(b), "AUTO -all") {
				add("loopdev", "FAIL", "host mdadm auto-assembly is not disabled (/etc/mdadm/mdadm.conf needs 'AUTO -all'); the host would assemble learner RAID arrays")
			}
		}
	} else {
		add("incus", "OK", "disabled (scenario mode unavailable)")
	}
	return report(out)
}

func report(out []check) error {
	fails := 0
	for _, c := range out {
		if c.level == "FAIL" {
			fails++
		}
		fmt.Printf("[%-4s] %-9s %s\n", c.level, c.name, c.msg)
	}
	if fails > 0 {
		return fmt.Errorf("%d check(s) failed", fails)
	}
	return nil
}
