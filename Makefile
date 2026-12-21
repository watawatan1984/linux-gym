# ============================================================
# linux-gym Makefile
# ------------------------------------------------------------
# 開発・テスト・ビルド・運用のタスク定義。CI もこのターゲットを呼ぶ。
#
# 使い方:
#   make help              # 利用可能なタスク一覧
#   make test              # Docker 不要のテスト一式（CI 必須ゲート）
#   make test-all          # 実 Docker を使う統合・E2E テストまで全部
#   make build             # bin/linuxgym をビルド
#   make release           # linux/amd64・arm64 のリリース成果物
#
# 注意: 以前の Makefile はレシピ内の改行崩れで構文エラーになっており、
# CI 側の `|| true` で失敗が隠れていた。現行版は CI で実行検証している。
# ============================================================

.PHONY: help bootstrap env-check dev-up dev-down dev-restart dev-logs dev-status \
        build release image-drill image-incus web-install web-build web-test \
        fmt-check vet test test-unit test-integration test-e2e test-all \
        contents-validate contents-test scenarios-test browser-test spec-check spec-list docs docs-check \
        redmine-sync redmine-check slack-notify slack-check clean check

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

PROJECT_ROOT    := $(shell pwd)
ENV_FILE        ?= .env
DOCKER_ENV_FILE ?= .env.docker
COMPOSE_FILE    := docker/compose.yml

GO          ?= go
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS     := -s -w -X main.version=$(VERSION)
DRILL_IMAGE ?= linuxgym-drill:dev
COVERPKG    := ./src/...

# ---------------------------------------------------------------------------
# ヘルプ
# ---------------------------------------------------------------------------
help: ## 利用可能なタスク一覧を表示
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

# ---------------------------------------------------------------------------
# 初期化
# ---------------------------------------------------------------------------
bootstrap: ## プロジェクト初期化 (.env 作成・スクリプト権限付与)
	@bash scripts/bootstrap.sh

env-check: ## 環境変数ファイルの存在確認
	@if [ ! -f $(ENV_FILE) ]; then echo "ERROR: $(ENV_FILE) が見つかりません。cp .env.example .env してください"; exit 1; fi
	@echo "OK: $(ENV_FILE) が存在します"

# ---------------------------------------------------------------------------
# Docker 開発環境（Go / Node / docker CLI 入りの開発コンテナ）
# ---------------------------------------------------------------------------
dev-up: ## Docker 開発環境を起動
	docker compose -f $(COMPOSE_FILE) up -d --build
	@echo "開発環境が起動しました。docker compose -f $(COMPOSE_FILE) exec dev bash で接続してください"

dev-down: ## Docker 開発環境を停止
	docker compose -f $(COMPOSE_FILE) down

dev-restart: dev-down dev-up ## Docker 開発環境を再起動

dev-logs: ## コンテナログを表示
	docker compose -f $(COMPOSE_FILE) logs -f

dev-status: ## コンテナ状態を表示
	docker compose -f $(COMPOSE_FILE) ps

# ---------------------------------------------------------------------------
# ビルド
# ---------------------------------------------------------------------------
web-install: ## フロントエンド依存をロックファイルどおりに導入 (npm ci)
	cd web && npm ci --no-audit --no-fund

web-build: ## SPA をビルド (web/static/app に出力し Go バイナリへ埋め込む)
	cd web && npm run build

build: ## bin/linuxgym をビルド (CGO 無効・-trimpath)
	mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/linuxgym ./cmd/linuxgym

release: web-build ## linux/amd64・arm64 のバイナリと SHA256SUMS を dist/ に作成
	mkdir -p dist
	rm -f dist/linuxgym-linux-* dist/SHA256SUMS
	for arch in amd64 arm64; do \
	  CGO_ENABLED=0 GOOS=linux GOARCH=$$arch $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dist/linuxgym-linux-$$arch ./cmd/linuxgym; \
	done
	cd dist && sha256sum linuxgym-linux-* > SHA256SUMS && cat SHA256SUMS

image-drill: ## ドリル用サンドボックスイメージをビルド
	docker build -t $(DRILL_IMAGE) images/drill

image-incus: ## シナリオ用 Incus ベースイメージをビルドして linuxgym プロジェクトへ取り込む (要 docker + incus-admin)
	images/incus/build-images.sh

# ---------------------------------------------------------------------------
# テスト (TDD)
# ---------------------------------------------------------------------------
fmt-check: ## gofmt の差分がないことを確認
	@out="$$(gofmt -l cmd src tests web/embed.go)"; if [ -n "$$out" ]; then echo "gofmt が必要: $$out"; exit 1; fi

vet: ## go vet (全ビルドタグ)
	$(GO) vet -tags 'integration e2e' ./...

test-unit: ## ユニットテスト (race 検出・カバレッジ付き)
	$(GO) test -race -count=1 -coverpkg=$(COVERPKG) -coverprofile=coverage.unit.out ./tests/unit/...
	$(GO) tool cover -func=coverage.unit.out | tail -n 1

web-test: ## フロントエンドの型検査とユニットテスト
	cd web && npm run typecheck && npm test

contents-validate: ## 教材 (contents/) のスキーマ・参照整合性を検証
	$(GO) run ./cmd/linuxgym contents:validate -dir contents

test: fmt-check vet test-unit contents-validate web-test spec-check docs-check ## Docker 不要のテスト一式 (CI 必須ゲート)

test-integration: image-drill ## 統合テスト (実 Docker。全ドリルの採点可能性検証を含む)
	LINUXGYM_TEST_DRILL_IMAGE=$(DRILL_IMAGE) $(GO) test -tags integration -count=1 -timeout 20m ./tests/integration/...

test-e2e: image-drill ## E2E テスト (HTTP + WebSocket 端末 + 実 Docker)
	LINUXGYM_TEST_DRILL_IMAGE=$(DRILL_IMAGE) $(GO) test -tags e2e -count=1 -timeout 10m ./tests/e2e/...

test-all: test test-integration test-e2e ## すべてのテスト

contents-test: image-drill ## 全ドリルを実コンテナで「未回答=不合格 / 誤答=不合格 / 模範解答=合格」検証
	$(GO) run ./cmd/linuxgym contents:test -dir contents -image $(DRILL_IMAGE) -workers 6

scenarios-test: build ## 全シナリオを実 Incus で検証 (開始→誤答→リセット→模範解答→クイズ)。LINUXGYM_* の設定が必要
	./bin/linuxgym scenarios:test -v

browser-test: ## 実ブラウザ E2E (Chromium/Firefox/WebKit/モバイル)。起動中のサービスと LINUXGYM_E2E_PASSWORD が必要
	cd tests/browser && npm ci --no-audit --no-fund && npx playwright test

# ---------------------------------------------------------------------------
# 仕様駆動開発 (Spec Driven Development)
# ---------------------------------------------------------------------------
spec-check: ## 各仕様に受入基準があり、参照するテストファイルが実在するか検証
	@bash scripts/spec-check.sh

spec-list: ## 仕様ファイル一覧を表示
	@find specs/feature-specs -type f -name '*.md' | sort

# ---------------------------------------------------------------------------
# ドキュメント (Documentation as Code)
# ---------------------------------------------------------------------------
docs: ## ドキュメント一覧を表示
	@find docs -type f -name '*.md' | sort

docs-check: ## 必須ドキュメントの存在確認 (欠けていれば失敗)
	@fail=0; for f in README.md CLAUDE.md AGENTS.md docs/architecture.md docs/domain-model.md docs/api-spec.md \
	  docs/plan/enterprise-plan.md docs/security/threat-model.md docs/operations/runbook.md; do \
	  if [ -f "$$f" ]; then echo "  [OK] $$f"; else echo "  [MISSING] $$f"; fail=1; fi; \
	done; exit $$fail

# ---------------------------------------------------------------------------
# Redmine / Slack 連携
# ---------------------------------------------------------------------------
redmine-sync: env-check ## Redmine チケット・プロジェクト情報を同期
	@bash scripts/setup-redmine.sh

redmine-check: ## Redmine 連携設定を確認 (URL と識別子のみ表示)
	@if [ -f $(ENV_FILE) ]; then grep -E '^(REDMINE_URL|REDMINE_PROJECT_IDENTIFIER)=' $(ENV_FILE) || true; fi

slack-notify: env-check ## Slack テスト通知を送信
	@bash scripts/notify-slack.sh "🚀 linux-gym 開発環境が起動しました"

slack-check: ## Slack 連携設定の有無を確認 (値は表示しない)
	@if [ -f $(ENV_FILE) ]; then for k in SLACK_WEBHOOK_URL SLACK_BOT_TOKEN SLACK_CHANNEL; do \
	  if grep -Eq "^$$k=\"?[^\"]+" $(ENV_FILE); then echo "$$k: 設定あり"; else echo "$$k: 未設定"; fi; done; fi

# ---------------------------------------------------------------------------
# クリーンアップ
# ---------------------------------------------------------------------------
clean: ## ビルド成果物とテスト用コンテナを削除 (確認あり)
	@read -rp "bin/ dist/ coverage と linuxgym テストコンテナを削除しますか? (y/N): " ans; [ "$$ans" = "y" ] || [ "$$ans" = "Y" ] || exit 0; \
	rm -f bin/linuxgym dist/linuxgym-linux-* dist/SHA256SUMS coverage.*.out; \
	ids="$$(docker ps -aq --filter label=io.linuxgym.session=test --filter label=io.linuxgym.session=contenttest)"; \
	if [ -n "$$ids" ]; then docker rm -f $$ids; fi; echo "クリーンアップ完了"

# ---------------------------------------------------------------------------
# 全チェック (CI 相当・Docker 不要部分)
# ---------------------------------------------------------------------------
check: test ## make test の別名
