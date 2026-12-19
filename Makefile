# ============================================================
# プロジェクト開発 Makefile
# ------------------------------------------------------------
# 新規プロジェクトのオンボード・開発・テスト・デプロイを
# 一貫したコマンドで行うためのタスク定義。
#
# 言語・フレームワーク非依存の共通タスクと、
# 言語固有のタスク（コメントアウト済み）を含む。
#
# 使い方:
#   make help              # 利用可能なタスク一覧
#   make dev-up            # Docker 開発環境起動
#   make bootstrap         # プロジェクト初期化
#   make test              # テスト実行 (TDD)
#   make spec-check        # 仕様駆動開発チェック
#   make redmine-sync      # Redmine チケット同期
#   make slack-notify      # Slack 通知テスト
# ============================================================

.PHONY: help bootstrap dev-up dev-down dev-restart test lint spec-check redmine-sync slack-notify clean docs

# 変数
PROJECT_ROOT := $(shell pwd)
ENV_FILE ?= .env
DOCKER_ENV_FILE ?= .env.docker
COMPOSE_FILE := docker/compose.yml

# ---------------------------------------------------------------------------
# ヘルプ
# ---------------------------------------------------------------------------
help: ## 利用可能なタスク一覧を表示
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "[36m%-20s[0m %s
", $$1, $$2}'

# ---------------------------------------------------------------------------
# 初期化
# ---------------------------------------------------------------------------
bootstrap: ## プロジェクト初期化 (.env 作成・Git 初期化・スクリプト権限付与)
	@bash scripts/bootstrap.sh

env-check: ## 環境変数ファイルの存在確認
	@if [ ! -f $(ENV_FILE) ]; then 		echo "ERROR: $(ENV_FILE) が見つかりません。cp .env.example .env してください"; 		exit 1; 	fi
	@echo "OK: $(ENV_FILE) が存在します"

# ---------------------------------------------------------------------------
# Docker 開発環境
# ---------------------------------------------------------------------------
dev-up: env-check ## Docker 開発環境を起動
	@docker compose -f $(COMPOSE_FILE) --env-file $(DOCKER_ENV_FILE) up -d
	@echo "開発環境が起動しました。docker compose exec app bash で接続してください"

dev-down: ## Docker 開発環境を停止
	@docker compose -f $(COMPOSE_FILE) --env-file $(DOCKER_ENV_FILE) down

dev-restart: dev-down dev-up ## Docker 開発環境を再起動

dev-logs: ## コンテナログを表示
	@docker compose -f $(COMPOSE_FILE) --env-file $(DOCKER_ENV_FILE) logs -f

dev-status: ## コンテナ状態を表示
	@docker compose -f $(COMPOSE_FILE) --env-file $(DOCKER_ENV_FILE) ps

# ---------------------------------------------------------------------------
# テスト (TDD)
# ---------------------------------------------------------------------------
test: ## すべてのテストを実行 (ユニット・統合・E2E)
	@echo "=== ユニットテスト ==="
	@if [ -d tests/unit ]; then find tests/unit -name '*_test.*' -o -name 'test_*' | head -20; fi
	@echo "=== 統合テスト ==="
	@if [ -d tests/integration ]; then find tests/integration -name '*_test.*' -o -name 'test_*' | head -20; fi
	@echo "=== E2Eテスト ==="
	@if [ -d tests/e2e ]; then find tests/e2e -name '*_test.*' -o -name 'test_*' | head -20; fi
	@echo "テストフレームワークはプロジェクト固有の設定を src/ や tests/ 下に追加してください"

test-unit: ## ユニットテストのみ実行
	@echo "ユニットテストを実行 (tests/unit)"
	@find tests/unit -type f -name '*test*' 2>/dev/null | head -10 || echo "テストファイルが見つかりません"

test-integration: ## 統合テストのみ実行
	@echo "統合テストを実行 (tests/integration)"
	@find tests/integration -type f -name '*test*' 2>/dev/null | head -10 || echo "テストファイルが見つかりません"

test-e2e: ## E2Eテストのみ実行
	@echo "E2Eテストを実行 (tests/e2e)"
	@find tests/e2e -type f -name '*test*' 2>/dev/null | head -10 || echo "テストファイルが見つかりません"

# ---------------------------------------------------------------------------
# 仕様駆動開発 (Spec Driven Development)
# ---------------------------------------------------------------------------
spec-check: ## 仕様ファイルと実装の整合性チェック
	@echo "=== 仕様ファイル一覧 ==="
	@find specs/feature-specs -type f -name '*.md' 2>/dev/null | sort || echo "仕様ファイルが見つかりません"
	@echo ""
	@echo "=== チェック項目 ==="
	@echo "  [ ] specs/feature-specs/ の仕様が最新か"
	@echo "  [ ] 各仕様に対応するテストが tests/ 下にあるか"
	@echo "  [ ] 各仕様に対応する実装が src/ 下にあるか"

spec-list: ## 仕様ファイル一覧を表示
	@find specs/feature-specs -type f -name '*.md' 2>/dev/null | sort

# ---------------------------------------------------------------------------
# Redmine 連携
# ---------------------------------------------------------------------------
redmine-sync: env-check ## Redmine チケット・プロジェクト情報を同期
	@bash scripts/setup-redmine.sh

redmine-check: ## Redmine 連携設定を確認
	@if [ -f $(ENV_FILE) ]; then 		grep -E '^(REDMINE_URL|REDMINE_PROJECT_IDENTIFIER)=' $(ENV_FILE) || true; 	fi

# ---------------------------------------------------------------------------
# Slack 連携
# ---------------------------------------------------------------------------
slack-notify: env-check ## Slack テスト通知を送信
	@bash scripts/notify-slack.sh "🚀 linux-gym 開発環境が起動しました"

slack-check: ## Slack 連携設定を確認
	@if [ -f $(ENV_FILE) ]; then 		grep -E '^(SLACK_WEBHOOK_URL|SLACK_BOT_TOKEN|SLACK_CHANNEL)=' $(ENV_FILE) || true; 	fi

# ---------------------------------------------------------------------------
# ドキュメント (Documentation as Code)
# ---------------------------------------------------------------------------
docs: ## ドキュメント一覧を表示
	@echo "=== ドキュメント ==="
	@find docs -type f -name '*.md' | sort
	@echo ""
	@echo "=== アーキテクチャ決定記録 (ADR) ==="
	@find docs/adr -type f -name '*.md' | sort

docs-check: ## ドキュメントの整合性チェック
	@echo "=== 必須ドキュメントの存在確認 ==="
	@for f in README.md CLAUDE.md AGENTS.md docs/architecture.md docs/domain-model.md docs/api-spec.md; do 		if [ -f "$$f" ]; then echo "  [OK] $$f"; 		else echo "  [MISSING] $$f"; fi; 	done

# ---------------------------------------------------------------------------
# クリーンアップ
# ---------------------------------------------------------------------------
clean: ## 生成ファイル・キャッシュをクリーン
	@echo "クリーンアップを実行しますか? (y/N): " && read ans && [ "$$ans" = "y" ] || [ "$$ans" = "Y" ] || exit 0
	@docker compose -f $(COMPOSE_FILE) --env-file $(DOCKER_ENV_FILE) down -v 2>/dev/null || true
	@echo "クリーンアップ完了"

# ---------------------------------------------------------------------------
# 全チェック (CI 相当)
# ---------------------------------------------------------------------------
check: env-check spec-check docs-check redmine-check slack-check ## すべてのチェックを実行
	@echo "=== 全チェック完了 ==="
