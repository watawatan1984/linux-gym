# linux-gym（Linux Dojo）

スマホやタブレットのブラウザから本物の Linux を触り、短いドリルと障害対応シナリオで手を動かして覚えるための個人用学習プラットフォームです。

- **基礎コマンド練習**: 実際の端末で見本を試す基本操作 5 レッスンと、ログ調査・ファイル収集・CSV 集計・引き継ぎを行う複合練習 4 レッスン
- **千本ノック**: 1 問 1〜3 分のドリル（520 問・9 分野）を初級・中級・上級から選び、10 問 1 セットで。間隔反復（Leitner 5 段階）で苦手を繰り返し出題。ヒントと模範解答を問題画面で確認できる
- **反射トレーニング**: 実務で毎日打つコマンドを、見本なしで 3 回続けて速く打てるまで繰り返す（カード 185 枚）。正解は千本ノックの本数に入る
- **シナリオ**: 障害対応 5 本・NAS 構築 5 本の長い課題（Incus。既定は無効、NAS は特権コンテナのため別途有効化）
- **実戦辞書**: コマンドとキー操作の解説、自由に試せる練習環境
- 採点は本物の環境の状態をスクリプトで確認します（記述式の正誤判定ではありません）

計画と設計判断: [改訂計画](docs/plan/enterprise-plan.md) / [ADR](docs/adr/) / [アーキテクチャ](docs/architecture.md) / [脅威モデル](docs/security/threat-model.md) / [運用手順書](docs/operations/runbook.md) / [性能の計測結果](docs/operations/performance.md) / [画面のデザインの決まりごと](docs/ui/design-system.md)

## 構成

| 部分 | 技術 |
|---|---|
| サーバー | Go 1.27（標準ライブラリの `net/http`）、単一の静的バイナリ |
| 画面 | React 19 + TypeScript + Vite、xterm.js（バイナリに埋め込み）。デザインの決まりごとは [docs/ui/design-system.md](docs/ui/design-system.md) |
| DB | SQLite（WAL、pure Go ドライバ） |
| 学習環境 | ドリル: Docker（硬化済みコンテナ）、シナリオ: Incus |
| 公開 | `tailscale serve`（tailnet 内のみ） |

## 開発の始め方

必要なもの: Go 1.27.5 以降（1.27.4 以前は標準ライブラリに既知の脆弱性があるため go.mod で拒否）、Node.js 22 以降、Docker Engine 25 以降。

```bash
make web-install          # フロントの依存（package-lock どおり）
make image-drill          # ドリル用イメージ linuxgym-drill:dev を作る
make test                 # 書式・vet・単体テスト・教材検証・フロントのテスト・仕様/文書チェック
make test-integration     # 実 Docker での隔離テストと全ドリルの品質ゲート
make test-e2e             # 実 HTTP + WebSocket + Docker の通し
make contents-test        # 全ドリルの品質ゲートだけを並列で（未回答・誤答で不合格／模範解答で合格）
make browser-test         # 実ブラウザ（Chromium/Firefox/WebKit/モバイル）。起動中のサービスと LINUXGYM_E2E_PASSWORD が必要
make scenarios-test       # 全シナリオを実 Incus で（runbook §5。使い捨ての検証機で）
make web-build && make build   # 画面をビルドしてから bin/linuxgym を作る（画面を埋め込む）
```

手元で動かす:

```bash
export LINUXGYM_PUBLIC_ORIGIN=http://localhost:8080 LINUXGYM_INSECURE_DEV=true \
       LINUXGYM_DRILL_IMAGE=linuxgym-drill:dev LINUXGYM_DB_PATH=.data/dev.db \
       LINUXGYM_CONTENTS_DIR=contents LINUXGYM_BACKUP_DIR=.data/backups
./bin/linuxgym migrate
./bin/linuxgym user:create -admin me # 管理者を作る（パスワードを聞かれる）。ほかのユーザーは画面の「マイページ」から追加
./bin/linuxgym serve                 # http://localhost:8080
```

Docker 開発環境（`make dev-up` / VS Code の Reopen in Container）も使えます。Dev Container は Docker ソケットをマウントするため、開発専用として扱ってください。

## 教材の追加

1. `contents/drills/<カテゴリ>/NNN-名前.yaml` を追加（setup・verify・solution・wrong（誤答）の各スクリプトとヒント）。006 番以降は `scripts/drillgen/` の生成器で管理しています（`python3 scripts/drillgen/generate.py`）
2. `make contents-validate` で形式を確認（同じ問題文・同じ setup+verify の重複も拒否）
3. `make contents-test` で「準備直後は不合格 → 誤答でも不合格 → 模範解答で合格 → リセットで不合格に戻る」を確認
4. シナリオは `contents/scenarios/<id>/` に scenario.yaml と setup / verify / solution / wrong の各 .sh を置き、`linuxgym scenarios:test` で確認
5. CI でも同じ検証が走り、通らないとマージできません

反射トレーニングのカードは `contents/reflex/*.yaml` に書きます（正解と、ありがちな間違いの両方が必須）。`make contents-validate` が両方を確かめます。

## 本番への配備

[運用手順書](docs/operations/runbook.md) の §2〜§3 を参照してください。要点: systemd サービスとして専用ユーザーで動かし、`127.0.0.1:8080` を `tailscale serve` で tailnet 内に HTTPS 公開します。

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
