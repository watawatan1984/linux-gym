#!/usr/bin/env bash
# ============================================================
# Slack 通知スクリプト (notify-slack.sh)
# ------------------------------------------------------------
# Slack Incoming Webhook または Bot Token を使用してメッセージを送信する。
#
# 使い方:
#   方法1: 引数でメッセージを指定
#     bash scripts/notify-slack.sh "こんにちは"
#
#   方法2: .env を読み込んで送信
#     set -a && . .env && set +a
#     bash scripts/notify-slack.sh "デプロイ完了: linux-gym"
#
#   方法3: 標準入力からメッセージを受け取る
#     echo "障害が発生しました" | bash scripts/notify-slack.sh
#
# 環境変数:
#   SLACK_WEBHOOK_URL  - Incoming Webhook URL（推奨）
#   SLACK_BOT_TOKEN    - Slack Bot Token（xoxb-で始まる）
#   SLACK_CHANNEL      - 通知先チャンネル（#general など）
#   SLACK_USERNAME     - 送信者名
#   SLACK_ICON_EMOJI   - アイコン絵文字
# ============================================================
set -euo pipefail

# .env の読み込み（スクリプトと同じディレクトリの親にある .env）
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ENV_FILE="$PROJECT_ROOT/.env"

if [[ -f "$ENV_FILE" ]]; then
  # shellcheck disable=SC1090
  set -a
  # shellcheck source=/dev/null
  . "$ENV_FILE"
  set +a
fi

# 設定値（デフォルト）
SLACK_WEBHOOK_URL="${SLACK_WEBHOOK_URL:-}"
SLACK_BOT_TOKEN="${SLACK_BOT_TOKEN:-}"
SLACK_CHANNEL="${SLACK_CHANNEL:-#general}"
SLACK_USERNAME="${SLACK_USERNAME:-project-bot}"
SLACK_ICON_EMOJI="${SLACK_ICON_EMOJI:-:rocket:}"

# メッセージ取得（引数または標準入力）
if [[ $# -gt 0 ]]; then
  MESSAGE="$*"
else
  MESSAGE="$(cat)"
fi

if [[ -z "$MESSAGE" ]]; then
  echo "使用方法: $0 \"通知メッセージ\""
  echo "または: echo \"メッセージ\" | $0"
  echo ""
  echo "必要な環境変数:"
  echo "  SLACK_WEBHOOK_URL または SLACK_BOT_TOKEN"
  exit 1
fi

# Webhook URL または Bot Token のいずれかが必要
if [[ -z "$SLACK_WEBHOOK_URL" && -z "$SLACK_BOT_TOKEN" ]]; then
  echo "[ERROR] SLACK_WEBHOOK_URL または SLACK_BOT_TOKEN を .env に設定してください"
  exit 1
fi

# タイムスタンプ付きメッセージを作成
TIMESTAMP=$(date '+%Y-%m-%d %H:%M:%S %Z')
FULL_MESSAGE="*[$TIMESTAMP]* $MESSAGE"

# 送信
if [[ -n "$SLACK_WEBHOOK_URL" ]]; then
  # Incoming Webhook で送信
  PAYLOAD=$(python3 -c "
import json, sys
payload = {
    'text': sys.argv[1],
    'username': sys.argv[2],
    'icon_emoji': sys.argv[3],
    'channel': sys.argv[4],
}
print(json.dumps(payload, ensure_ascii=False))
" "$FULL_MESSAGE" "$SLACK_USERNAME" "$SLACK_ICON_EMOJI" "$SLACK_CHANNEL")

  HTTP_CODE=$(curl -sS -o /dev/null -w "%{http_code}" -X POST -H "Content-Type: application/json" \
       -d "$PAYLOAD" "$SLACK_WEBHOOK_URL" || true)

  if [[ "$HTTP_CODE" == "200" ]]; then
    echo "[OK] Slack へ通知を送信しました (Webhook, HTTP $HTTP_CODE)"
  else
    echo "[ERROR] Slack 通知に失敗しました (HTTP $HTTP_CODE)"
    exit 1
  fi

elif [[ -n "$SLACK_BOT_TOKEN" ]]; then
  # Bot Token で送信
  PAYLOAD=$(python3 -c "
import json, sys
payload = {
    'channel': sys.argv[1],
    'text': sys.argv[2],
    'username': sys.argv[3],
    'icon_emoji': sys.argv[4],
}
print(json.dumps(payload, ensure_ascii=False))
" "$SLACK_CHANNEL" "$FULL_MESSAGE" "$SLACK_USERNAME" "$SLACK_ICON_EMOJI")

  HTTP_CODE=$(curl -sS -o /dev/null -w "%{http_code}" -X POST -H "Content-Type: application/json" \
       -H "Authorization: Bearer $SLACK_BOT_TOKEN" \
       -d "$PAYLOAD" \
       "https://slack.com/api/chat.postMessage" || true)

  if [[ "$HTTP_CODE" == "200" ]]; then
    echo "[OK] Slack へ通知を送信しました (Bot Token, HTTP $HTTP_CODE)"
  else
    echo "[ERROR] Slack 通知に失敗しました (HTTP $HTTP_CODE)"
    exit 1
  fi
fi
