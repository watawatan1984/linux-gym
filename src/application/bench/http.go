package bench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sync"
	"time"
)

// HTTPTarget is a running Linux Gym (e.g. the installed systemd service).
type HTTPTarget struct {
	BaseURL  string
	Username string
	Password string
}

// HTTP measures the API and page response times a browser sees: login,
// the dashboard API, the dictionary API and the SPA shell, each requested
// requests times with the given number of concurrent clients.
func HTTP(ctx context.Context, rec *Recorder, t HTTPTarget, requests, concurrency int) error {
	base, err := url.Parse(t.BaseURL)
	if err != nil {
		return err
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	var csrf string
	if err := rec.Time("http.login", func() error {
		body, _ := json.Marshal(map[string]string{"username": t.Username, "password": t.Password})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base.JoinPath("/api/auth/login").String(), bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", base.Scheme+"://"+base.Host)
		resp, err := c.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			return fmt.Errorf("login: %d %s", resp.StatusCode, b)
		}
		var r struct {
			CSRF string `json:"csrf_token"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
			return err
		}
		csrf = r.CSRF
		return nil
	}); err != nil {
		return err
	}
	_ = csrf // GETs need only the cookie
	for _, path := range []string{"/api/dashboard", "/api/dictionary", "/api/scenarios", "/"} {
		name := "http.GET " + path
		jobs := make(chan struct{})
		var wg sync.WaitGroup
		for w := 0; w < concurrency; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range jobs {
					_ = rec.Time(name, func() error {
						req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base.JoinPath(path).String(), nil)
						resp, err := c.Do(req)
						if err != nil {
							return err
						}
						_, _ = io.Copy(io.Discard, resp.Body)
						resp.Body.Close()
						if resp.StatusCode != http.StatusOK {
							return fmt.Errorf("%s: HTTP %d", path, resp.StatusCode)
						}
						return nil
					})
				}
			}()
		}
		for i := 0; i < requests; i++ {
			jobs <- struct{}{}
		}
		close(jobs)
		wg.Wait()
	}
	return nil
}
