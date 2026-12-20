# 機能仕様: Web ターミナルとサンドボックス隔離

- 版: 1.0 / 2026-12-20
- 関連: docs/linux_dojo.md §3.1・§6.3・§7.3、ADR-0004

## 受入基準

```gherkin
Feature: Web ターミナル
  Scenario: 接続
    Given ログイン済みで自分のセッションが running
    When /ws/terminal/{id} に自サイトの Origin で接続し、最初に resize を送る
    Then 一般ユーザー ubuntu の bash が指定サイズの PTY で開く
    And  出力はバイナリフレームで届き、制御はテキスト(JSON)フレームで届く

  Scenario: 拒否
    Then 他サイトの Origin からの接続は 403
    And  他人のセッションは 4404、停止中は 4409、同時 3 本超は 4429 で閉じる

Feature: サンドボックス
  Scenario: ドリル用コンテナ
    Then ネットワークなし・読み取り専用ルート・CapDrop ALL（最小限の追加のみ）・pids/メモリ/CPU 上限・ログ無効で起動する
    And  /workspace と /home/ubuntu のみ実行可能な tmpfs、/tmp 等は noexec
    And  sudo・chmod・chown・kill は学習者が使える

  Scenario: 後始末
    Then 無操作 30 分・開始から 4 時間・セット完了・新セッション開始のいずれかでコンテナを破棄する
    And  再起動時に DB とコンテナの状態を突き合わせ、孤児コンテナを削除する
    And  稼働中のはずのコンテナが停止・消失していたら（Docker 再起動・OOM 後）1 分以内にセッションを閉じる
    And  コンテナ一覧が取得できないときはセッションを閉じない
```

## 対応テスト
- tests/integration/docker_runtime_test.go
- tests/unit/infra_test.go（TestDockerContainerConfigIsHardened）
- tests/unit/app_test.go（TestReaperIdleAndMaxLifetimeAndRetry, TestReconcileAfterCrash, TestReaperClosesSessionsWhoseInstanceDied, TestReconcileTreatsStoppedInstanceAsDead, TestOneActiveSessionPerUserAndCapacity）
- tests/e2e/e2e_test.go
