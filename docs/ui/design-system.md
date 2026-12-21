# 画面のデザインの決まりごと（デザインシステム）

- 版: 1.0 / 2026-12-21
- 実装: [`web/src/styles.css`](../../web/src/styles.css)（トークンと部品）、[`web/src/theme.ts`](../../web/src/theme.ts)（テーマ切り替え）、[`web/src/icons.tsx`](../../web/src/icons.tsx)
- 検査: [`web/src/tokens.test.ts`](../../web/src/tokens.test.ts)（コントラスト）、[`tests/unit/webui_test.go`](../../tests/unit/webui_test.go)（初回読み込みの予算）、[`tests/browser/ui.spec.ts`](../../tests/browser/ui.spec.ts)（画面比較・Web Vitals）、[`.github/workflows/ui.yml`](../../.github/workflows/ui.yml)（Lighthouse・バンドルサイズ）
- 仕様: [specs/feature-specs/20261221-ui-redesign.md](../../specs/feature-specs/20261221-ui-redesign.md)

## 1. 方針

1. **作業の邪魔をしない**: 画面の主役はターミナルと問題文。装飾は線・余白・文字の太さで表し、色はアクセント 1 色と状態色（合格・不合格・注意）だけ。
2. **速さを守る**: フォントはすべて端末のシステムフォント（ダウンロードなし）。画像・アイコンはインライン SVG。ターミナル（xterm.js）はターミナルのある画面でだけ読み込む。
3. **誰でも読める**: 文字と背景のコントラストは WCAG 2.x AA（本文 4.5:1、入力欄の枠 3:1）を自動テストで確認。キーボードだけで全操作でき、フォーカスは常に見える。
4. **明るさを選べる**: OS の設定に従う「自動」のほか、ライト・ダークを固定できる（ヘッダーのテーマボタン。選択は端末のブラウザに保存）。

## 2. トークン

色はすべて `light-dark(ライト, ダーク)` の組で定義する。`light-dark()` に未対応のブラウザはライトの値になる。

| トークン | ライト | ダーク | 用途 |
|---|---|---|---|
| `--bg` | `#f6f6f4` | `#0a0a0c` | ページの地 |
| `--surface` / `--surface-2` | `#ffffff` / `#efefec` | `#131316` / `#1b1b20` | パネル / 一段沈んだ面 |
| `--line` / `--line-strong` | `#e2e2de` / `#85858d` | `#26262c` / `#6a6a74` | 区切り線 / 入力欄の枠（3:1 以上） |
| `--fg` / `--fg-2` / `--muted` | `#111113` / `#45454c` / `#64646c` | `#f3f3f4` / `#c6c6cc` / `#9c9ca6` | 本文 / 補足 / 注記（すべて 4.5:1 以上） |
| `--accent` / `--on-accent` | `#2348d8` / `#fff` | `#93acff` / `#0a0a0c` | 主ボタン・リンク・進捗 |
| `--ok` `--ng` `--warn`（と `-soft`） | `#11703a` `#b4232a` `#7a4f00` | `#5ee08f` `#ff7b7b` `#ffc95a` | 合格・不合格・注意（淡い面と組で使う） |
| `--term-bg` | `#0d0e12` | 同じ | ターミナルは両テーマとも暗色（ANSI 色の読みやすさのため） |

文字: 16px 基準で `--fs-xs`(12) `sm`(14) `base`(16) `md`(18) `lg`(22) `xl`(28) `2xl`(36)、数字の大見出し `--fs-display`（48〜76px、画面幅で可変）。数字は等幅数字（`.num`）。

余白: 4px 刻み `--s1`(4)〜`--s8`(64)。角丸 `--r1`(6) `--r2`(10) `--r3`(16)。

動き: `--t1` 120ms（色・押下）、`--t2` 220ms（ドロワー・進捗バー）。`prefers-reduced-motion: reduce` のときは 0ms にし、アニメーションを止める。

## 3. 画面の骨組み

- **ヘッダー**: ロゴ・主ナビ（ダッシュボード／シナリオ／辞書／マイページ。現在地は `aria-current="page"`）・表示名・テーマ・ログアウト。
- **スマートフォン（幅 720px 以下）**: 主ナビは画面下のタブバー（指が届く位置、高さ 60px）。ドリル・シナリオ・サンドボックスではタブバーを消し、ターミナルに場所を譲る。
- **作業画面**: 左に問題（進捗バー・難易度・問題文・ヒント・採点結果）、右にターミナル（上にツールバー、下に補助キー）。スマートフォンでは上下に並べる。
- **辞書ドロワー**: Ctrl+K（Mac は ⌘K）で開閉。開くと検索欄にフォーカスし、Esc か背景で閉じ、元の場所にフォーカスを戻す。

## 4. 性能の予算と計測

| 項目 | 予算・基準 | 検査 |
|---|---|---|
| 初回読み込みの JavaScript | gzip 100 kB 以下、xterm.js を含まない | `TestBuiltUI` |
| 初回読み込みの CSS | gzip 10 kB 以下 | `TestBuiltUI` |
| 画面の見た目 | 基準画像との差が 2% 以内（ターミナル・ドリル本文・学習カレンダーは比較から除外） | `ui.spec.ts` の `toHaveScreenshot` |
| Lighthouse（性能・アクセシビリティ・ベストプラクティス）、LCP・CLS・TBT | PR ごとに数値を記録 | `ui.yml` のジョブ概要 |
| 実ブラウザの LCP・CLS・最も遅い操作（INP の元になる Event Timing） | PR ごとに数値を記録 | `ui.spec.ts` の `web vitals` |

改善前後の数値は PR #5 の説明と [docs/ui/README.md](README.md) にまとめている。

## 5. 基準画像の更新

画面を意図して変えたときは、`ui.yml` が比較に失敗し、新しい画像をジョブログに `LGFILE` 行として出す（`scripts/ci/print-files.sh`）。見た目を確認してから `tests/browser/__screenshots__/` に置き換えてコミットする。基準画像は GitHub Actions の Ubuntu 24.04 と Noto CJK フォントで作ったもので、ほかの環境では一致しない。
