#!/bin/bash
# Redmine REST API の薄いラッパー（.env.ai の値を使う）
#   .ai/redmine.sh issues                 # 自分の未完了チケット一覧
#   .ai/redmine.sh issue 123              # チケット詳細（コメント履歴つき）
#   .ai/redmine.sh note 123 "本文"        # コメント追記
#   .ai/redmine.sh status 123 <status_id> # ステータス変更
#   .ai/redmine.sh statuses               # ステータス ID 一覧
#   .ai/redmine.sh raw GET /projects.json # 任意の API
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; . ./.env.ai; set +a

# Cloudflare Access のサービストークン（CF_ACCESS_CLIENT_ID・CF_ACCESS_CLIENT_SECRET）があれば Web の URL（REDMINE_WEB_URL）へ、
# 無ければ LAN の URL（REDMINE_URL）へ送る。トークンの値は表示しない
if [ -n "${CF_ACCESS_CLIENT_ID:-}" ] && [ -n "${CF_ACCESS_CLIENT_SECRET:-}" ] && [ -n "${REDMINE_WEB_URL:-}" ]; then
  BASE=${REDMINE_WEB_URL%/}
  CF=(-H "CF-Access-Client-Id: $CF_ACCESS_CLIENT_ID" -H "CF-Access-Client-Secret: $CF_ACCESS_CLIENT_SECRET")
else
  BASE=${REDMINE_URL%/}
  CF=()
fi
api(){ # method path [json]
  curl -fsS -X "$1" -A "adbuddy-redmine-client/1.0" "${CF[@]}" -H "X-Redmine-API-Key: $REDMINE_API_KEY" -H 'Content-Type: application/json' \
    ${3:+--data "$3"} "$BASE$2"
}
cmd=${1:-issues}; shift || true
case "$cmd" in
  issues)   api GET "/issues.json?project_id=$REDMINE_PROJECT&assigned_to_id=me&status_id=open&limit=100" \
              | jq -r '.issues[] | "#\(.id)\t[\(.status.name)]\t\(.subject)"' ;;
  all)      api GET "/issues.json?project_id=$REDMINE_PROJECT&status_id=open&limit=100" \
              | jq -r '.issues[] | "#\(.id)\t[\(.status.name)]\t\(.assigned_to.name // "-")\t\(.subject)"' ;;
  issue)    api GET "/issues/$1.json?include=journals,attachments,relations" | jq . ;;
  note)     api PUT "/issues/$1.json" "$(jq -n --arg n "$2" '{issue:{notes:$n}}')" && echo "ok" ;;
  status)   api PUT "/issues/$1.json" "$(jq -n --argjson s "$2" '{issue:{status_id:$s}}')" && echo "ok" ;;
  statuses) api GET /issue_statuses.json | jq -r '.issue_statuses[] | "\(.id)\t\(.name)"' ;;
  raw)      api "$1" "$2" "${3:-}" ;;
  *) sed -n '2,8p' "$0"; exit 1 ;;
esac
