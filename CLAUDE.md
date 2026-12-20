# linux-gym — Claude Code 向け AI 作業ルール

このリポジトリは Linux 学習プラットフォーム「Linux Dojo」の実装です（プロジェクトテンプレートから作成）。
Claude Code などの AI エージェントは以下を守って作業してください。

## このプロジェクト固有の情報

- 何を作るか: Linux 実践学習プラットフォーム（[原計画](docs/linux_dojo.md)、[改訂計画](docs/plan/enterprise-plan.md)）
- 技術: Go 1.27（標準ライブラリ中心）、React 19 + TypeScript、SQLite、Docker（ドリル）、Incus（シナリオ）
- コマンド:
  - `make test` … 書式・vet・単体（race）・教材検証・フロント・仕様/文書チェック（PR 前に必須）
  - `make test-integration` / `make test-e2e` … 実 Docker が必要
  - `make contents-test` … 全ドリルの品質ゲート（教材を変えたら必須）
- 変えるときの注意:
  - 学習環境のコンテナ定義は `src/infrastructure/dockerapi/runtime.go` の一か所だけ。硬化設定を弱める変更は ADR と脅威モデルの更新が必要
  - 採点スクリプトはファイルに書かず stdin で渡す（ADR-0006）。この方式を変えない
  - 依存の追加は理由を PR に書く。バージョンは完全一致で固定し、ロックファイルをコミットする
  - マイグレーションは新しい連番ファイルを追加する。適用済みのファイルは編集しない（起動時にチェックサムで拒否される）
  - 特権コンテナを作るコードは `LINUXGYM_ALLOW_PRIVILEGED_SCENARIOS` の確認を経ること（ADR-0005）

## 開発スタイル

- **Docker コンテナ開発**: 開発環境は基本的に Docker コンテナ内で構築（`.devcontainer/`, `docker/`）
- **ドキュメントアズコード**: 設計・仕様・運用はすべてコード（Markdown/Mermaid）として管理（`docs/`）
- **DDD（ドメイン駆動設計）**: ドメイン層・アプリケーション層・インフラ層・インターフェース層に分離（`src/`）
- **TDD（テスト駆動開発）**: テストファーストで実装（`tests/`）
- **Spec 駆動開発**: 実装前に `specs/feature-specs/` で仕様を策定
- **AI 駆動開発**: AI と人間が協調開発（`prompts/`, `AGENTS.md`）

## 編集してよい範囲

- `src/` 配下（プロジェクト固有の実装、DDD レイヤーを意識）
- `tests/` 配下（テストコード、TDD サイクルを守る）
- `specs/` 配下（機能仕様、Spec 駆動開発）
- `docs/` 配下（ドキュメント、ドキュメントアズコード）
- `scripts/` 配下（プロジェクト固有のスクリプト調整）
- `prompts/` 配下（AI プロンプトテンプレート）
- `README.md`, `CLAUDE.md`, `AGENTS.md`

## 編集禁止（または慎重に）

- `.env`（環境変数、ローカルのみ。Git コミット禁止）
- `.env.example`（テンプレート原本。項目追加のみ可、既存項目の削除は禁止）
- `.gitignore`（秘密情報の漏洩防止のため、除外項目の削除は禁止）
- `docker/compose.yml`（開発環境の共通定義。変更はチームで合意）
- `Makefile`（共通タスク定義）

## 最初の 5 手順（新規プロジェクト導入時）

1. テンプレートをコピーし、`.env.example` から `.env` を作成する
2. `.env` の `PROJECT_NAME`, `REDMINE_URL`, `REDMINE_API_KEY`, `SLACK_WEBHOOK_URL` 等を設定する
3. `make bootstrap` でプロジェクト初期化を実行する
4. `docs/onboarding.md` をプロジェクト固有の内容に更新し、チェックリストを進める
5. `specs/feature-specs/` に最初の機能仕様を作成し、TDD で実装する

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

## Redmine チケット作成時の注意

- チケットテンプレートは `templates/issue-templates/` にあるものを使用する
- バグ報告は `bug-report.md`、機能要望は `feature-request.md` をベースにする
- 優先度・担当者・バージョンは Redmine のプロジェクト設定に合わせる
- コミットメッセージにチケット番号を記載（例: `refs #123`, `fixes #123`）

## Slack 通知送信時の注意

- `scripts/notify-slack.sh` を使用し、`.env` の `SLACK_WEBHOOK_URL` または `SLACK_BOT_TOKEN` を読み込む
- 秘密情報（パスワード、トークン、APIキー）を Slack に送信しない
- 通知は `#general` または `.env` で指定したチャンネルに送信する

## Git コミットルール

- `.env`、*.log、secrets/ などはコミットしない（.gitignore 参照）
- コミットメッセージは日本語または英語で、変更内容を簡潔に記述する
- main ブランチへの直接 push は避け、PR を経由する
- PR には Redmine チケット番号と Slack 通知の有無を記載

## AI エージェント向け制約

- `.env` の内容を読み取らず、回答に含めない
- Redmine API キー、Slack Webhook URL などの秘密情報を出力しない
- テストファイルを変更せずに実装だけ行わない（TDD 原則）
- ドキュメント変更を伴うコード変更は、`docs/` も同時に更新する

## 合否基準（SLO ゲート）

- ユニットテスト合格率 100%
- 統合テスト合格率 100%
- `make spec-check` で仕様と実装の整合性が取れていること
- `make docs-check` で必須ドキュメントがすべて存在すること
