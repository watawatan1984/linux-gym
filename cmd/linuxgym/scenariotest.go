package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/watawatan1984/linux-gym/src/application/app"
	"github.com/watawatan1984/linux-gym/src/application/contenttest"
	"github.com/watawatan1984/linux-gym/src/infrastructure/config"
)

// scenariosTest runs the scenario quality gate against the configured Incus
// backend through the real application service (provisioning, loop devices,
// snapshot/reset, grading, quiz). It uses its own throw-away database so it
// never touches learner data.
func scenariosTest(args []string) error {
	fs := flag.NewFlagSet("scenarios:test", flag.ExitOnError)
	filter := fs.String("filter", "", "only scenarios whose id contains this")
	drafts := fs.Bool("include-drafts", false, "also run scenarios with status draft")
	verbose := fs.Bool("v", false, "print every step with the verify output")
	_ = fs.Parse(args)
	cfg, err := config.Load(nil)
	if err != nil {
		return err
	}
	if !cfg.IncusEnabled {
		return errors.New("LINUXGYM_INCUS_ENABLED=true is required (scenarios run on Incus)")
	}
	tmp, err := os.MkdirTemp("", "linuxgym-scenario-gate-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	cfg.DBPath = filepath.Join(tmp, "gate.db")
	log := newLogger(cfg.LogLevel)
	st, closeDB, err := openStore(cfg, log)
	if err != nil {
		return err
	}
	defer closeDB()
	cat, err := loadCatalog(cfg.ContentsDir)
	if err != nil {
		return err
	}
	svc := buildService(cfg, st, log, app.NopMetrics{}, cat)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Minute)
	defer cancel()
	pw := make([]byte, 24)
	_, _ = rand.Read(pw)
	uid, err := svc.CreateUser(ctx, "scenario-gate", hex.EncodeToString(pw))
	if err != nil {
		return err
	}
	user, err := st.UserByID(ctx, uid)
	if err != nil {
		return err
	}
	rt := incusRuntime(cfg)
	results := contenttest.RunScenarios(ctx, svc, rt, user, cat, *filter, *drafts)
	if len(results) == 0 {
		return errors.New("no scenario matched")
	}
	failed := 0
	for _, r := range results {
		if r.OK {
			fmt.Printf("ok    %-24s %s\n", r.ID, r.Duration.Round(time.Second))
		} else {
			failed++
			fmt.Printf("FAIL  %-24s %s\n", r.ID, r.Problem)
		}
		if *verbose || !r.OK {
			for _, s := range r.Steps {
				fmt.Printf("        %-20s %6s  %s\n", s.Name, s.Duration.Round(100*time.Millisecond), oneLine(s.Detail))
			}
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d scenario(s) failed", failed, len(results))
	}
	return nil
}

func oneLine(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " / ")
	if len(s) > 160 {
		s = s[:160] + "…"
	}
	return s
}
