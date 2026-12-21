# 機能仕様: シナリオケースモード（障害対応・NAS）

- 版: 1.1 / 2026-12-21（10 本を ready 化。CI の実 Incus で品質ゲート合格）
- 関連: docs/linux_dojo.md §3.3・§7.2、ADR-0005

## 受入基準

```gherkin
Feature: シナリオ
  Scenario: 起動
    Given Incus バックエンドが有効
    When シナリオを開始する
    Then NIC なし・資源上限付きの Incus システムコンテナが作られ、setup.sh 実行後に broken-init スナップショットが取られる

  Scenario: 段階的ヒント
    Then ヒントは Lv1→Lv2→Lv3 の順でしか開けず、開いた最大レベルが記録される

  Scenario: 採点とクイズ
    When verify.sh が合格する
    Then 振り返りクイズが表示され、回答後にクリア記録が残りインスタンスは破棄される

  Scenario: 特権シナリオ（NAS/RAID）
    Given LINUXGYM_ALLOW_PRIVILEGED_SCENARIOS=false（既定）
    Then 特権が必要なシナリオは起動を拒否し、一覧に理由を表示する
    Given 有効化されている
    Then ホストが保持中（holders あり）の loop デバイスは隔離し、割当前にメタデータ領域をゼロ化する
    And  ブロックデバイスを使うシナリオのリセットはスナップショットではなく再構築で行う
    And  NAS ラボは同時に 1 つだけ起動できる（md デバイス名はホスト共通のため）
    And  NAS インスタンスは md デバイス（メジャー 9）と、渡したディスク・md からの ext4 マウントだけを追加で許可される

  Scenario: リセット
    When 環境リセットする
    Then スナップショットへ戻したあと再起動し、systemd の起動完了（running / degraded）を待ってから操作を返す

  Scenario: シナリオの品質ゲート（ready の条件）
    Given ready のシナリオ
    Then 開始直後の verify は理由付きで不合格になる
    And  wrong.sh（もっともらしいが不十分な対処）のあとの verify も不合格になる
    And  リセット直後の verify は開始直後と同じ理由で不合格になる
    And  solution.sh のあとの verify は合格し、正解番号でクイズが正解と判定され、インスタンスが破棄される
```

## 対応テスト
- tests/unit/scenario_gate_test.go（品質ゲートの判定）
- `linuxgym scenarios:test`（CI の scenarios ジョブ。実 Incus + loop デバイスで全 10 本）
- tests/unit/app_test.go（TestScenarioFlowWithSnapshotResetAndQuiz, TestPrivilegedScenarioRefusedUnlessEnabled, TestNASScenarioLoopAllocationAndQuarantine）
- tests/unit/incus_test.go
- tests/unit/infra_test.go（TestLoopPoolCheckAndWipe, TestLoopAllocationIsExclusive）
