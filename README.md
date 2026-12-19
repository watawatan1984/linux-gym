# linux-gym

Linux 学習・環境構築のためのジムプロジェクトです。

このリポジトリは、プロジェクトテンプレート（`project-template`）を参考に、
Docker 開発環境・Redmine 連携・Slack 連携・ドキュメント整備を備えた状態で
オンボーディングを進めるためのプロジェクトです。

## 開発スタイル

| スタイル | 説明 | 配置場所 |
|---------|------|---------|
| **Docker コンテナ開発** | 開発環境は基本的に Docker コンテナ内で構築 | `docker/`, `.devcontainer/` |
| **ドキュメントアズコード** | 設計・仕様・運用はすべてコード（Markdown/Mermaid）として管理 | `docs/` |
| **DDD（ドメイン駆動設計）** | ドメイン層・アプリケーション層・インフラ層・インターフェース層に分離 | `src/{domain,application,infrastructure,interface}/` |
| **TDD（テスト駆動開発）** | テストファーストで実装 | `tests/{unit,integration,e2e}/` |
| **Spec 駆動開発** | 実装前に仕様を策定 | `specs/feature-specs/` |
| **AI 駆動開発** | AI と人間が協調開発 | `prompts/`, `AGENTS.md`, `CLAUDE.md` |

## クイックスタート

```bash
# 1. 環境変数ファイルを作成して編集
cp .env.example .env
chmod 600 .env
# .env 内の PROJECT_NAME, REDMINE_URL, REDMINE_API_KEY, SLACK_WEBHOOK_URL 等を書き換える

# 2. 初期化スクリプトを実行
bash scripts/bootstrap.sh

# 3. Docker 開発環境を起動
make dev-up
# または VS Code で「Reopen in Container」を実行

# 4. Redmine プロジェクトを作成（Redmine側でプロジェクトを作った後）
bash scripts/setup-redmine.sh
```

## 開発ワークフロー

### 1. 仕様策定（Spec 駆動開発）

```bash
# specs/feature-specs/ に機能仕様を作成
cat > specs/feature-specs/$(date +%Y%m%d)-機能名.md << 'EOF'
# 機能仕様: ...
EOF
```

### 2. テスト作成（TDD）

```bash
# tests/ 下にテストを先に作成
make test-unit          # ユニットテスト
make test-integration   # 統合テスト
make test-e2e           # E2Eテスト
```

### 3. 実装

```bash
# src/ 下に実装を追加（DDD レイヤーを意識）
make dev-up             # Docker 開発環境で開発
```

### 4. Redmine / Slack 連携

```bash
make redmine-sync       # Redmine 情報を同期
make slack-notify       # Slack テスト通知
```

## Redmine 連携

Redmine の REST API を使い、チケットの一覧取得・作成・更新を行います。

- 事前準備: Redmine で API を有効化し、API キーを取得する（マイページ → 設定 → API アクセスキー）
- `scripts/setup-redmine.sh` でプロジェクト・トラッカー・カスタムフィールドを整備
- `templates/issue-templates/` のチケットテンプレートを Redmine にインポートして活用

詳細は [`docs/redmine-setup.md`](docs/redmine-setup.md) を参照。

## AI エージェント向けルール

このリポジトリを AI エージェント（Claude Code 等）で編集する場合は、
[`AGENTS.md`](AGENTS.md) と [`CLAUDE.md`](CLAUDE.md) の作業ルールを守ってください。

## 新規プロジェクト導入チェックリスト

1. [ ] テンプレートをコピーしてプロジェクトフォルダを作成
2. [ ] `.env` を作成し、プロジェクト名・Redmine情報・Slack情報を設定
3. [ ] `.env.docker` を作成し、Docker開発環境用変数を設定
4. [ ] Redmine でプロジェクトを作成し、識別子を `.env` に記載
5. [ ] `scripts/setup-redmine.sh` を実行し、トラッカー・カスタムフィールドを整備
6. [ ] Slack Webhook URL または Bot Token を `.env` に記載
7. [ ] `scripts/notify-slack.sh` でテスト通知を送信し、Slack 連携を確認
8. [ ] `docs/onboarding.md` のチェックリストをすべて完了
9. [ ] `README.md` と `CLAUDE.md`、`AGENTS.md` をプロジェクト固有の内容に更新
10. [ ] `specs/feature-specs/` に最初の機能仕様を作成
11. [ ] TDD で最初の機能を実装

## セキュリティ注意

- `.env` には API キーや Webhook URL などの秘密情報を含むため、**絶対に Git にコミットしない**
- `.env.example` は値を空にした状態でコミットする
- Slack Webhook URL は漏洩すると外部からメッセージを送信されてしまうため、取り扱いに注意
- `docs/` 下にも秘密情報を記載しない
