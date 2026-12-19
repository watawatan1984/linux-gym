# 新規プロジェクト オンボードチェックリスト

このプロジェクトを新たに始めるときに、スムーズにオンボードするためのチェックリストです。
すべての項目を完了することで、Redmine チケット運用と Slack 通知が使える状態になります。

## 前提：テンプレートのコピー

```bash
cp -r /path/to/project-template /path/to/my-new-project
cd /path/to/my-new-project
```

---

## フェーズ1: 基本設定

| No. | 項目 | 内容 | 完了 |
|-----|------|------|------|
| 1 | `.env` 作成 | `cp .env.example .env` し、`chmod 600 .env` | [ ] |
| 2 | プロジェクト名設定 | `.env` の `PROJECT_NAME`, `PROJECT_SLUG`, `PROJECT_OWNER` を設定 | [ ] |
| 3 | Git 初期化 | `git init` し、最初のコミットを作成（`.env` は含めない） | [ ] |
| 4 | README 更新 | `README.md` と `CLAUDE.md` の `{{PROJECT_NAME}}` を実際のプロジェクト名に置換 | [ ] |

---

## フェーズ2: Redmine 連携

| No. | 項目 | 内容 | 完了 |
|-----|------|------|------|
| 5 | Redmine プロジェクト作成 | Redmine 画面でプロジェクトを作成し、識別子を確認 | [ ] |
| 6 | API キー取得 | Redmine マイページ → 設定 → API アクセスキー を取得 | [ ] |
| 7 | `.env` に Redmine 情報設定 | `REDMINE_URL`, `REDMINE_API_KEY`, `REDMINE_PROJECT_IDENTIFIER` を設定 | [ ] |
| 8 | トラッカー整備 | Redmine でバグ・機能・タスク・サポートトラッカーを確認・作成 | [ ] |
| 9 | チケットテンプレート導入 | `templates/issue-templates/` を Redmine にインポート、または運用ルール化 | [ ] |
| 10 | テストチケット作成 | Redmine でテストチケットを1件作成し、正常に動作することを確認 | [ ] |

---

## フェーズ3: Slack 連携

| No. | 項目 | 内容 | 完了 |
|-----|------|------|------|
| 11 | Slack Webhook または Bot 作成 | Slack アプリで Incoming Webhook または Bot Token を作成 | [ ] |
| 12 | `.env` に Slack 情報設定 | `SLACK_WEBHOOK_URL` または `SLACK_BOT_TOKEN`, `SLACK_CHANNEL` を設定 | [ ] |
| 13 | テスト通知送信 | `scripts/notify-slack.sh` でテストメッセージを送信し、Slack に届くことを確認 | [ ] |
| 14 | Redmine → Slack 連携設定 | Redmine プラグインまたはスクリプトでチケット更新通知を設定 | [ ] |

---

## フェーズ4: ドキュメント整備

| No. | 項目 | 内容 | 完了 |
|-----|------|------|------|
| 15 | プロジェクト概要書き込み | `README.md` にプロジェクトの目的・構成・セットアップ手順を記載 | [ ] |
| 16 | AI エージェント向けルール整備 | `CLAUDE.md` をプロジェクト固有の編集範囲・禁止事項に更新 | [ ] |
| 17 | 開発フロー文書化 | ブランチ戦略・PR ルール・コミットメッセージ規約を docs に追加 | [ ] |
| 18 | 運用手順文書化 | デプロイ手順・障害対応手順・バックアップ手順を docs に追加 | [ ] |

---

## フェーズ5: 最終確認

| No. | 項目 | 内容 | 完了 |
|-----|------|------|------|
| 19 | チケット駆動運用の開始 | すべての作業を Redmine チケットに紐付けて開始 | [ ] |
| 20 | Slack 通知の運用開始 | デプロイ・障害・チケット更新を Slack に通知 | [ ] |
| 21 | チェックリスト完了報告 | チームまたは関係者にオンボード完了を共有 | [ ] |

---

## よく使うコマンド集

```bash
# 環境変数を読み込む
set -a && . .env && set +a

# Slack テスト通知
bash scripts/notify-slack.sh "🚀 linux-gym オンボード完了"

# Redmine セットアップ（オプション）
bash scripts/setup-redmine.sh

# .env の値を確認（秘密部分はマスク）
grep -E '^(PROJECT_NAME|REDMINE_URL|SLACK_CHANNEL)=' .env
```

## トラブルシューティング

| 症状 | 対処 |
|------|------|
| `.env` の値が反映されない | `set -a && . .env && set +a` でエクスポートしてからスクリプトを実行 |
| Redmine API エラー | API キーの有効性、プロジェクト識別子の正確さを確認 |
| Slack 通知が届かない | Webhook URL の有効性、チャンネル名、`#` の有無を確認 |

オンボード完了後は、このチェックリストを `docs/onboarding.md` に残し、次回のプロジェクト作成時にテンプレートとして再利用してください。
