# 機能仕様: 認証・セッション・監査

- 版: 1.0 / 2026-12-20
- 関連: docs/security/threat-model.md

## 受入基準

```gherkin
Feature: 認証
  Scenario: ログイン
    Given CLI（linuxgym user:create）で作成したユーザー
    When 正しい資格情報でログインする
    Then __Host- プレフィックス・HttpOnly・Secure・SameSite=Strict の Cookie が発行される
    And  サーバーにはトークンの SHA-256 のみ保存される

  Scenario: 総当たり対策
    Then 同一ユーザー名または同一 IP で 15 分に 5 回失敗すると、正しいパスワードでも 429 になる

  Scenario: CSRF
    Then GET 以外は Origin 一致と X-CSRF-Token 一致の両方を要求する

  Scenario: 期限
    Then 無操作 12 時間・発行後 7 日で失効し、パスワード変更で全セッションが失効する

Feature: 監査ログ
  Then ログイン成否・セッション開始/終了・採点・リセット・ユーザー作成/変更を追記専用テーブルに記録する
  And  監査テーブルへの UPDATE は DB トリガーで拒否される
```

## 対応テスト
- tests/unit/app_test.go（TestLoginSecurity）
- tests/unit/httpapi_test.go
- tests/unit/infra_test.go（TestAuditIsAppendOnlyAndBackupWorks）
- tests/e2e/e2e_test.go（TestLoginRateLimit）
