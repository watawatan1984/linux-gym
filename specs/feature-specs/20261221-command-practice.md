# 基礎コマンド練習

## 受入基準

```gherkin
Feature: 基礎コマンド練習
  Scenario: どのレッスンからでも始める
    Given ログイン済み
    When ダッシュボードから基礎コマンド練習を開き、任意のレッスンを選ぶ
    Then レッスン専用のサンドボックスを初期化する
    And コマンドと期待する出力や変化を一手ずつ表示する
    And 「端末に入力」はコマンドを入力するだけで、実行と手順の移動は利用者が決める

  Scenario: 練習を切り替える
    Given 進行中の千本ノックまたは練習がある
    When 別のレッスンを始めるか最初からやり直す
    Then 現在の環境を終了することを確認してから切り替える
    And 確認時から環境が変わっていれば切り替えず、再確認を促す
    And レッスンの実行は千本ノックの成績や復習順に影響しない
```

## 対応テスト

- tests/e2e/learning_features_test.go
- tests/browser/learning-features.spec.ts
