# linux-gym — AI エージェント向け運用ルール

このリポジトリは、人間・AI が協調して開発するプロジェクトのボイラーテンプレートです。
Claude Code、Codex などの AI エージェントは以下のルールを守って作業してください。

## 開発スタイル

| スタイル | 説明 | 配置場所 |
|---------|------|---------|
| Docker コンテナ開発 | 開発環境は基本的に Docker コンテナ内 | `docker/`, `.devcontainer/` |
| ドキュメントアズコード | 設計・仕様・運用はすべてコードとして管理 | `docs/` |
| DDD | ドメイン駆動設計でレイヤー分離 | `src/{domain,application,infrastructure,interface}/` |
| TDD | テストファーストで実装 | `tests/{unit,integration,e2e}/` |
| Spec 駆動開発 | 実装前に仕様を策定 | `specs/feature-specs/` |
| AI 駆動開発 | AI と人間が協調開発 | `prompts/`, `AGENTS.md`, `CLAUDE.md` |

## 編集してよい範囲

- `src/` 配下（プロジェクト固有の実装）
- `tests/` 配下（テストコード）
- `specs/` 配下（機能仕様）
- `docs/` 配下（ドキュメント）
- `scripts/` 配下（スクリプト調整）
- `prompts/` 配下（AI プロンプト）
- `README.md`, `CLAUDE.md`, `AGENTS.md`

## 編集禁止（または慎重に）

- `.env`（秘密情報、Git コミット禁止）
- `.env.example`（テンプレート原本。項目追加のみ可）
- `.gitignore`（秘密情報漏洩防止）
- `docker/compose.yml`（開発環境の共通定義。変更はチームで合意）
- `Makefile`（共通タスク定義）

## 最初の 5 手順（新規プロジェクト導入時）

1. テンプレートをコピーし、`.env.example` から `.env` を作成する
2. `.env` の `PROJECT_NAME`, `REDMINE_URL`, `REDMINE_API_KEY`, `SLACK_WEBHOOK_URL` 等を設定
3. `make bootstrap` でプロジェクト初期化を実行
4. `docs/onboarding.md` のチェックリストを進める
5. `specs/feature-specs/` に最初の機能仕様を作成し、TDD で実装

## DDD レイヤー依存ルール

```
インターフェース層 → アプリケーション層 → ドメイン層
                              ↓
                      インフラストラクチャ層
```

- 外側のレイヤーは内側のレイヤーにのみ依存
- ドメイン層は他のどのレイヤーにも依存しない
- リポジトリはドメイン層でインターフェース定義、インフラ層で実装

## TDD 開発フロー

1. `specs/feature-specs/` で仕様を策定
2. `tests/` 下にテストを先に作成（レッド）
3. `src/` 下に実装を追加（グリーン）
4. リファクタリング
5. `make test` ですべてのテストを実行

## Spec 駆動開発フロー

1. `specs/feature-specs/YYYYMMDD-機能名.md` を作成
2. 受入基準を Gherkin 風で記述
3. 人間・AI でレビューし合意
4. テスト → 実装 の順で開発
5. `make spec-check` で整合性確認

## Redmine チケット連携

- すべての作業を Redmine チケットに紐付ける
- コミットメッセージにチケット番号を記載（例: `refs #123`, `fixes #123`）
- チケットテンプレートは `templates/issue-templates/` を使用
- `make redmine-sync` で Redmine 情報を同期（オプション）

## Slack 通知

- `scripts/notify-slack.sh` で通知を送信
- 秘密情報（パスワード、トークン、API キー）を Slack に送信しない
- `make slack-notify` でテスト通知

## Git コミットルール

- `.env`、*.log、secrets/ などはコミットしない（.gitignore 参照）
- コミットメッセージは日本語または英語で簡潔に記述
- main ブランチへの直接 push は避け、PR を経由する
- PR には Redmine チケット番号と Slack 通知の有無を記載

## AI エージェント向け制約

- `.env` の内容を読み取らず、回答に含めない
- Redmine API キー、Slack Webhook URL などの秘密情報を出力しない
- テストファイルを変更せずに実装だけ行わない（TDD 原則）
- ドキュメント変更を伴うコード変更は、`docs/` も同時に更新する
