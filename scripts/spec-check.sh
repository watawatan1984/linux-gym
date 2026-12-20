#!/usr/bin/env bash
# spec-check: every feature spec must have acceptance criteria and every
# test file it references must exist (Spec-driven development gate).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
shopt -s nullglob
specs=(specs/feature-specs/*.md)
if [ ${#specs[@]} -eq 0 ]; then
  echo "[NG] specs/feature-specs/ に仕様がありません"
  exit 1
fi
fail=0
for f in "${specs[@]}"; do
  if ! grep -q '受入基準' "$f"; then
    echo "[NG] $f: 受入基準の節がありません"
    fail=1
  fi
  refs=$(grep -oE 'tests/[A-Za-z0-9_./-]+\.go' "$f" | sort -u || true)
  if [ -z "$refs" ]; then
    echo "[NG] $f: 対応するテストファイルへの参照がありません"
    fail=1
  fi
  for t in $refs; do
    if [ ! -f "$t" ]; then
      echo "[NG] $f: 参照しているテスト $t が存在しません"
      fail=1
    fi
  done
done
if [ $fail -eq 0 ]; then
  echo "spec-check OK (${#specs[@]} specs)"
fi
exit $fail
