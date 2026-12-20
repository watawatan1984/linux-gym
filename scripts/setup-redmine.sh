#!/usr/bin/env bash
# ============================================================
# Redmine セットアップスクリプト (setup-redmine.sh)
# ------------------------------------------------------------
# Redmine REST API を使用して、プロジェクト関連の設定を整備する:
#   - プロジェクトの存在確認（識別子）
#   - トラッカーの一覧取得・不足トラッカーの作成
#   - チケットカテゴリの作成
#
# 事前に .env で REDMINE_URL, REDMINE_API_KEY, REDMINE_PROJECT_IDENTIFIER を設定してください。
# ============================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ENV_FILE="$PROJECT_ROOT/.env"

# .env の読み込み
if [[ -f "$ENV_FILE" ]]; then
  # shellcheck disable=SC1090
  set -a
  # shellcheck source=/dev/null
  . "$ENV_FILE"
  set +a
else
  echo "[ERROR] .env が見つかりません。先に .env を作成してください（cp .env.example .env）"
  exit 1
fi

# 必須環境変数のチェック
for var in REDMINE_URL REDMINE_API_KEY REDMINE_PROJECT_IDENTIFIER; do
  if [[ -z "${!var:-}" ]]; then
    echo "[ERROR] 環境変数 $var が設定されていません (.env を確認してください)"
    exit 1
  fi
done

REDMINE_URL="${REDMINE_URL%/}"  # 末尾のスラッシュを削除
API_KEY="$REDMINE_API_KEY"
PROJECT_IDENTIFIER="$REDMINE_PROJECT_IDENTIFIER"

echo "=== Redmine セットアップを開始 ==="
echo "Redmine URL: $REDMINE_URL"
echo "プロジェクト識別子: $PROJECT_IDENTIFIER"

# curl の存在確認
if ! command -v curl >/dev/null 2>&1; then
  echo "[ERROR] curl がインストールされていません"
  exit 1
fi

# Redmine API リクエスト用ヘッダー関数
redmine_get() {
  local path="$1"
  curl -sS -H "X-Redmine-API-Key: $API_KEY" \
       -H "Content-Type: application/json" \
       "${REDMINE_URL}${path}.json"
}

redmine_post() {
  local path="$1"
  local body="$2"
  curl -sS -X POST -H "X-Redmine-API-Key: $API_KEY" \
       -H "Content-Type: application/json" \
       -d "$body" \
       "${REDMINE_URL}${path}.json"
}

# プロジェクトの存在確認
echo ""
echo "--- プロジェクト存在確認 ---"
PROJECT_JSON=$(redmine_get "/projects/$PROJECT_IDENTIFIER" || true)
if echo "$PROJECT_JSON" | grep -q '"errors"'; then
  echo "[WARN] プロジェクト '$PROJECT_IDENTIFIER' が見つかりません。Redmine 側でプロジェクトを作成してから再実行してください"
  echo "レスポンス: $PROJECT_JSON"
else
  PROJECT_NAME=$(echo "$PROJECT_JSON" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('project',{}).get('name','(unknown)'))" 2>/dev/null || echo "(unknown)")
  echo "[OK] プロジェクト '$PROJECT_NAME' (識別子: $PROJECT_IDENTIFIER) が存在します"
fi

# トラッカー一覧取得
echo ""
echo "--- トラッカー一覧 ---"
TRACKERS_JSON=$(redmine_get "/trackers" || true)
if echo "$TRACKERS_JSON" | grep -q '"errors"'; then
  echo "[WARN] トラッカー一覧の取得に失敗しました: $TRACKERS_JSON"
else
  echo "$TRACKERS_JSON" | python3 -c "
import sys,json
d=json.load(sys.stdin)
for t in d.get('trackers',[]):
    print('  id={} name={}'.format(t['id'], t['name']))
" 2>/dev/null || echo "$TRACKERS_JSON"
fi

# 推奨トラッカーの存在確認（名前ベース）
echo ""
echo "--- 推奨トラッカー確認 ---"
for tracker_name in "バグ" "機能" "タスク" "サポート"; do
  # 簡易確認: 一覧に含まれているかチェック
  if echo "$TRACKERS_JSON" | python3 -c "import sys,json; d=json.load(sys.stdin); names=[t['name'] for t in d.get('trackers',[])]; sys.exit(0 if '$tracker_name' in names else 1)" 2>/dev/null; then
    echo "[OK] トラッカー '$tracker_name' は存在します"
  else
    echo "[INFO] トラッカー '$tracker_name' が見つかりません。Redmine 画面で手動追加するか、API で作成してください"
  fi
done

# チケットカテゴリの作成（プロジェクト識別子があれば）
echo ""
echo "--- チケットカテゴリ作成（オプション）---"
if [[ -n "${PROJECT_IDENTIFIER:-}" ]]; then
  for category in "バグ報告" "機能要望" "一般" "ドキュメント"; do
    BODY=$(printf '{"category":{"name":"%s"}}' "$category")
    RESP=$(redmine_post "/projects/$PROJECT_IDENTIFIER/categories" "$BODY" || true)
    if echo "$RESP" | grep -q '"errors"'; then
      # 既に存在する場合などは無視
      echo "[INFO] カテゴリ '$category': 作成スキップまたはエラー ($RESP)"
    else
      echo "[OK] カテゴリ '$category' を作成しました"
    fi
  done
fi

echo ""
echo "=== Redmine セットアップ完了 ==="
echo "Redmine 画面でプロジェクト設定を確認し、必要に応じてトラッカー・ロール・権限を調整してください"
echo "チケットテンプレートは templates/issue-templates/ をご活用ください"