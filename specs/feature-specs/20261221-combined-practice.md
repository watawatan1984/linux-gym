# 複合練習

## 受入基準

```gherkin
Feature: 複合練習
  Scenario: 基礎練習から仕事を選ぶ
    Given ログイン済み
    When 基礎コマンド練習の一覧を開く
    Then 基本コマンド5件と複合練習4件を選べる
    And 各複合練習の目的と使用するコマンドが一覧で分かる
    And 複合練習は履修順に関係なく選べる

  Scenario: 手順をつなげて最終ファイルを確認する
    Given 目的に合う練習用データが入ったサンドボックスを開いた
    When 見本どおりに端末を操作する
    Then 失敗ログ、提出用フォルダ、CSVの集計表、引き継ぎ用アーカイブを各レッスンで確認できる
    And 端末への入力と実行は別の操作で、先へ進むタイミングは利用者が決める
    And やり直すと練習用データが元に戻り、自分で作ったファイルは消える
```

## 対応テスト

- tests/e2e/combined_practice_test.go
- tests/browser/combined-practice.spec.ts
- web/src/practice/Practice.test.tsx
