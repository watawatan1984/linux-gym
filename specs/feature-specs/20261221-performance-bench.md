# 機能仕様: 性能・長時間運用の計測（linuxgym bench）

- 版: 1.0 / 2026-12-21
- 関連: docs/plan/enterprise-plan.md §3・§10、docs/operations/performance.md

## 受入基準

```gherkin
Feature: 計測
  Scenario: ドリルとシナリオの計測
    Given 使い捨ての DB と実際のサンドボックス（Docker / Incus）
    When linuxgym bench を実行する
    Then セット開始・端末接続・キー入力の表示・採点・次の問題へ・スキップ・リセット・終了の時間を回数・失敗数・最小・p50・p95・最大で出力する
    And  p50 と p95 は最近順位法で求める
    And  失敗は時間の集計に含めず、失敗数として別に数える

  Scenario: 長時間運用
    When 計測の後に指定回数のセットを追加で回す
    Then 開始時・計測後・追加後の goroutine 数・ヒープ・開いているファイル・残ったインスタンスを出力する
    And  失敗が 1 件でもある、インスタンスが残る、goroutine かファイルが開始時より 20 以上増えたときは終了コード 1

  Scenario: 起動直後の最初の学習者
    When サービスが起動する
    Then バックグラウンドで使い捨てのドリル用コンテナを 1 つ起動し、コマンドを 1 回実行して削除する
    And  学習セッションは作らず、コンテナも残さない（途中で落ちた残りは次の起動時の突き合わせで消える）

  Scenario: 本番での監視
    Then /metrics は go_goroutines・go_memstats_heap_alloc_bytes・process_open_fds を出す
```

## 対応テスト
- tests/unit/bench_test.go（TestBenchSummarizeNearestRank, TestBenchRecorderCountsErrorsSeparately, TestBenchDrillRoundDrivesTheRealService）
- tests/unit/infra_test.go（TestMetricsExposeProcessHealth）
- tests/unit/warmup_test.go（TestWarmUpStartsAndRemovesOneThrowawayInstance, TestWarmUpReportsCreateFailureAndLeavesNothing）
- tests/browser/linuxgym.spec.ts（measure page load and terminal keystroke echo）
