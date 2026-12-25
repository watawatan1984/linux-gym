# 機能仕様: 千本ノックモード（ドリルセット）

- 版: 1.0 / 2026-12-20
- 更新: 2026-12-25 出題はクラス（初級・中級・上級）ごとになった。[20261225-drill-classes.md](20261225-drill-classes.md) を参照
- 関連: docs/linux_dojo.md §3.2・§5.2、docs/plan/enterprise-plan.md §4

## 目的
基礎コマンドとエディタ操作を、毎日 10 問 × 5 セットの反復で「考えずに指が動く」水準にする。

## 受入基準

```gherkin
Feature: ドリルセット
  Scenario: セットの編成
    Given 学習者に復習期限が来たドリルと未出題ドリルがある
    When 「次の10問を始める」を押す
    Then 選んだクラスから、復習 7 問（Box の低い順）と新規 3 問（易しい順、実務でよく使うものを先に）が出題される
    And  不足分は他方のプールと期限前の復習で補われる

  Scenario: 採点と次問
    Given 1 問目を解いた
    When 「採点する」を押す
    Then verify スクリプトが学習者から見えない経路（stdin）で root 実行される
    And  合格なら SRS が更新され、作業ディレクトリと学習者プロセスが初期化され、次の問題が配置される
    And  不合格なら理由が表示され、何度でも再挑戦できる

  Scenario: 間隔反復ルール
    Then ヒントなし・一発・目安時間内の合格は Box+1（上限5、間隔 1/2/5/14/30 日）
    And  それ以外の合格は Box 据え置き・2 日後
    And  スキップは Box 1・翌日

  Scenario: 教材品質ゲート
    Given ready のドリル
    Then 未回答の状態で verify が「不合格」かつ理由を出力する（誤合格の防止）
    And  誤答（wrong_script: もっともらしい間違い）のあとも verify が理由付きで「不合格」になる
    And  模範解答のあと verify が「合格」する（誤不合格の防止）
    And  環境リセット後は再び「不合格」に戻る

  Scenario: 千本ノックの問題数
    Then ready のドリルは 300 問以上あり、9 分野それぞれ 30 問以上ある
    And  同じ問題文、または同じ setup と verify の組み合わせのドリルは登録できない
```

## 対応テスト
- tests/unit/srs_test.go
- tests/unit/app_test.go（TestDrillSetLifecycle）
- tests/integration/content_drills_test.go（全ドリルの品質ゲート。4 コンテナで並列）
- tests/unit/content_test.go（TestCatalogLoads の 300 問・各分野 30 問、TestCatalogRejectsDuplicateDrills）
- tests/browser/linuxgym.spec.ts（実ブラウザで端末に解答を入力して採点）
- tests/e2e/e2e_test.go（ブラウザと同じプロトコルでの通し）
