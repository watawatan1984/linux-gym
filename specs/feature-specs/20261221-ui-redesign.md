# 機能仕様: 画面の作り直し（デザインシステム・全画面・性能計測）

- 版: 1.0 / 2026-12-21
- 関連: docs/ui/design-system.md、docs/ui/README.md、.github/workflows/ui.yml

## 受入基準

```gherkin
Feature: デザインの決まりごと
  Scenario: 色
    Then すべての色はトークンで、ライトとダークの値を持つ
    And  本文・補足・注記・リンク・状態色はどちらのテーマでも背景に対して 4.5:1 以上（web/src/tokens.test.ts）
    And  入力欄の枠は 3:1 以上
  Scenario: テーマ
    When ヘッダーのテーマボタンを押す
    Then 自動 → ライト → ダーク → 自動 の順に切り替わり、選択はブラウザに残る（web/src/theme.test.ts）
  Scenario: 動きを減らす設定
    Given OS で「視差効果を減らす」を選んでいる
    Then アニメーションと遷移は止まる

Feature: 全画面の作り直し
  Scenario: 既存の操作
    Then ログイン、初回のパスワード変更、ダッシュボード、ドリル、シナリオ、辞書、サンドボックス、マイページの操作は今までと同じ名前で使える
    And  実ブラウザのテスト（tests/browser/linuxgym.spec.ts）が chromium・firefox・webkit・mobile で通る
  Scenario: スマートフォン
    Then 主ナビは画面下のタブバーになり、ターミナルの画面ではタブバーを出さない
  Scenario: キーボード
    Then すべての操作にキーボードで届き、フォーカスが見える
    And  辞書ドロワーは Ctrl+K で開き、Esc で閉じてフォーカスを戻す

Feature: 性能を落とさない
  Scenario: 初回読み込み
    Then 最初に読み込む JavaScript は gzip 100 kB 以下で、xterm.js を含まない（tests/unit/webui_test.go）
    And  最初に読み込む CSS は gzip 10 kB 以下
    And  index.html にインラインのスクリプトがない（CSP script-src 'self'）
  Scenario: 計測
    Then PR ごとに Lighthouse（ログイン・ダッシュボード、モバイル・デスクトップ）とバンドルサイズと実ブラウザの LCP・CLS・最も遅い操作を記録する
  Scenario: 画面比較
    Then 主要 6 画面（ライト・ダーク、デスクトップ・モバイル）を基準画像と比べ、差が 2% を超えたら失敗する
```

## テスト

- tests/unit/webui_test.go（初回読み込みの予算・CSP・テーマ色）
- web/src/tokens.test.ts、web/src/theme.test.ts、web/src/dashboard.test.ts
- tests/browser/ui.spec.ts（画面比較・Web Vitals）、tests/browser/linuxgym.spec.ts（既存の操作）
