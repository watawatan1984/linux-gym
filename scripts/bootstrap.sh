#!/usr/bin/env bash
# ============================================================
# プロジェクト初期化スクリプト (bootstrap.sh)
# ------------------------------------------------------------
# 新規プロジェクト作成時に実行し、以下を行う:
#   1. .env.example から .env をコピー（存在しない場合のみ）
#   2. .env のパーミッションを 600 に設定
#   3. 必要に応じて Git リポジトリを初期化
#   4. スクリプトに実行権限を付与
# ============================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== linux-gym プロジェクト初期化を開始 ==="

# 1. .env の作成
if [[ ! -f "$PROJECT_ROOT/.env" ]]; then
  if [[ -f "$PROJECT_ROOT/.env.example" ]]; then
    cp "$PROJECT_ROOT/.env.example" "$PROJECT_ROOT/.env"
    chmod 600 "$PROJECT_ROOT/.env"
    echo "[OK] .env を作成しました (.env.example からコピー)"
    echo "[INFO] .env を編集し、Redmine/Slack 情報を設定してください"
  else
    echo "[WARN] .env.example が見つかりません。.env の作成をスキップします"
  fi
else
  echo "[INFO] .env は既に存在します。コピーをスキップします"
fi

# 2. スクリプトに実行権限を付与
chmod +x "$PROJECT_ROOT"/scripts/*.sh 2>/dev/null || true
echo "[OK] スクリプトに実行権限を付与しました"

# 3. Git 初期化（オプション）
if [[ ! -d "$PROJECT_ROOT/.git" ]]; then
  read -rp "Git リポジトリを初期化しますか? (y/N): " init_git
  if [[ "$init_git" == "y" || "$init_git" == "Y" ]]; then
    git init "$PROJECT_ROOT"
    echo "[OK] Git リポジトリを初期化しました"
    echo "[INFO] .env は .gitignore で除外されるためコミットされません"
  else
    echo "[INFO] Git 初期化をスキップしました"
  fi
else
  echo "[INFO] Git リポジトリは既に存在します"
fi

# 4. 完了メッセージ
echo ""
echo "=== 初期化完了 ==="
echo "次のステップ:"
echo "  1. .env を編集し、REDMINE_URL / REDMINE_API_KEY / SLACK_WEBHOOK_URL 等を設定"
echo "  2. docs/onboarding.md のチェックリストを進める"
echo "  3. Redmine プロジェクトを作成し、識別子を .env に記載"
echo "  4. bash scripts/setup-redmine.sh で Redmine 整備（オプション）"
echo "  5. bash scripts/notify-slack.sh 'テスト通知' で Slack 連携を確認"
