#!/usr/bin/env bash
# Verify the installed systemd deployment on a real systemd host (CI runner
# or a staging VM). Exercises start / stop / restart, crash recovery
# (Restart=on-failure), a Docker restart (Wants=, not Requires=), the backup
# timer's service and the unit's sandboxing. Never run against production:
# it kills and restarts the service.
set -euo pipefail
[ "$(id -u)" -eq 0 ] || { echo "run as root" >&2; exit 1; }
BASE=${LINUXGYM_E2E_BASE_URL:-http://localhost:8080}
step() { printf '\n== %s\n' "$*"; }
fail() { echo "FAIL: $*" >&2; journalctl -u linuxgym.service -n 80 --no-pager >&2 || true; exit 1; }
wait_ready() {
  for _ in $(seq 60); do
    if curl -fsS --max-time 2 "$BASE/readyz" >/dev/null 2>&1; then return 0; fi
    sleep 1
  done
  fail "readyz did not become ready"
}
prop() { systemctl show -p "$1" --value linuxgym.service; }

step "unit is enabled and running"
systemctl is-enabled --quiet linuxgym.service || fail "linuxgym.service is not enabled"
systemctl is-enabled --quiet linuxgym-backup.timer || fail "linuxgym-backup.timer is not enabled"
systemctl is-active --quiet linuxgym.service || fail "linuxgym.service is not active"
[ "$(prop User)" = linuxgym ] || fail "service does not run as the linuxgym user"
wait_ready
curl -fsS "$BASE/healthz" >/dev/null || fail "healthz"
code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/dashboard")
[ "$code" = 401 ] || fail "unauthenticated API returned $code (want 401)"

step "restart keeps serving"
pid1=$(prop MainPID)
systemctl restart linuxgym.service
wait_ready
pid2=$(prop MainPID)
[ "$pid1" != "$pid2" ] || fail "MainPID did not change on restart"

step "crash (SIGKILL) is recovered by Restart=on-failure"
n0=$(prop NRestarts)
kill -9 "$pid2"
for _ in $(seq 30); do
  [ "$(prop NRestarts)" -gt "$n0" ] && systemctl is-active --quiet linuxgym.service && break
  sleep 1
done
[ "$(prop NRestarts)" -gt "$n0" ] || fail "service was not restarted after SIGKILL"
wait_ready

step "stop / start"
systemctl stop linuxgym.service
if curl -fsS --max-time 2 "$BASE/healthz" >/dev/null 2>&1; then fail "still answering after stop"; fi
[ "$(prop ActiveState)" = inactive ] || fail "not inactive after stop ($(prop ActiveState))"
systemctl start linuxgym.service
wait_ready

step "Docker restart does not take the service down"
pid3=$(prop MainPID)
systemctl restart docker.service
systemctl is-active --quiet linuxgym.service || fail "linuxgym stopped when docker restarted"
[ "$(prop MainPID)" = "$pid3" ] || fail "linuxgym was restarted by a docker restart (should be Wants=)"
wait_ready

step "backup service writes a backup"
systemctl start linuxgym-backup.service
ls /var/backups/linuxgym/*.db* >/dev/null 2>&1 || ls /var/backups/linuxgym/* >/dev/null 2>&1 || fail "no backup written to /var/backups/linuxgym"
[ "$(stat -c %U /var/lib/linuxgym/linuxgym.db)" = linuxgym ] || fail "database not owned by linuxgym"
[ "$(stat -c %a /var/lib/linuxgym/linuxgym.db)" = 600 ] || fail "database mode is $(stat -c %a /var/lib/linuxgym/linuxgym.db) (want 600)"

step "sandboxing exposure"
systemd-analyze security linuxgym.service --no-pager | tail -n 1
score=$(systemd-analyze security linuxgym.service --no-pager | tail -n1 | grep -Eo '[0-9]+\.[0-9]+' | head -n1)
awk -v s="$score" 'BEGIN { exit !(s < 5.0) }' || fail "exposure score $score is not below 5.0"

step "no panics in the journal"
if journalctl -u linuxgym.service --no-pager | grep -E '"level":"ERROR".*panic|^panic:|goroutine [0-9]+ \[running\]'; then fail "panic in the journal"; fi
echo
echo "systemd deployment verified"
