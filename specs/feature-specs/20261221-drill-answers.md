# 千本ノックの模範解答

## 受入基準

```gherkin
Feature: 模範解答を見る
  Scenario: 今の問題の解答を見る
    Given ログイン済みで千本ノックに取り組んでいる
    When 「模範解答を見る」を押す
    Then 今の問題のコマンドやキー操作を表示する
    And 準備・採点・自動テストのスクリプトは送らない
    And 端末の状態と問題の位置は変わらない
    And 次の問題ではその問題の操作まで解答は表示されない

  Scenario: 解答を見て学び直す
    When 模範解答を参考に端末を操作して採点に通る
    Then 正解数に加算され、習熟度の判定はヒントを使ったときと同じになる
```

## 対応テスト

- tests/unit/drill_answer_test.go
- tests/e2e/learning_features_test.go
- tests/browser/learning-features.spec.ts
