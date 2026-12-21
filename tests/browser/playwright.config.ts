import { defineConfig, devices } from "@playwright/test";

// Real-browser E2E tests. They run against an already running Linux Gym
// (in CI: the systemd unit installed by deploy/install.sh on the runner).
//   LINUXGYM_E2E_BASE_URL   default http://localhost:8080
//   LINUXGYM_E2E_PASSWORD   password of the e2e-<project> users
//   LINUXGYM_CONTENTS_DIR   contents directory (to look up drill solutions)
export default defineConfig({
  testDir: ".",
  testMatch: /.*\.spec\.ts/,
  // Screen baselines (ui.spec.ts), made on the Linux CI runner.
  snapshotPathTemplate: "{testDir}/__screenshots__/{projectName}/{arg}{ext}",
  // Each project logs in as its own user; one drill session per user.
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: 120_000,
  expect: { timeout: 20_000 },
  forbidOnly: !!process.env.CI,
  reporter: [["list"], ["html", { open: "never", outputFolder: "playwright-report" }]],
  use: {
    baseURL: process.env.LINUXGYM_E2E_BASE_URL ?? "http://localhost:8080",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
    locale: "ja-JP",
    timezoneId: "Asia/Tokyo",
  },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "firefox", use: { ...devices["Desktop Firefox"] } },
    { name: "webkit", use: { ...devices["Desktop Safari"] } },
    { name: "mobile", use: { ...devices["Pixel 7"] } },
  ],
});
