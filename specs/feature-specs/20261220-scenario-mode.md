# 機能仕様: シナリオケースモード（障害対応・NAS）

- 版: 1.0 / 2026-12-20（実装済み・実 Incus での検証は未実施）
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
```

## 対応テスト
- tests/unit/app_test.go（TestScenarioFlowWithSnapshotResetAndQuiz, TestPrivilegedScenarioRefusedUnlessEnabled, TestNASScenarioLoopAllocationAndQuarantine）
- tests/unit/incus_test.go
- tests/unit/infra_test.go（TestLoopPoolCheckAndWipe, TestLoopAllocationIsExclusive）
