# ドメインモデル

コードの場所: `src/domain`（フレームワーク・DB・Docker に依存しない純粋な Go）。

## 1. 用語

| 用語 | 意味 | コード |
|---|---|---|
| ドリル（千本ノック） | 1 問 1〜3 分の小問。準備・採点・模範解答のスクリプトを持つ | `content.Drill` |
| クラス | 初級・中級・上級。ドリルの難易度 1 / 2 / 3 以上から決まる | `content.Level` |
| 反射カード | 状況を読んでコマンドを 1 行打つカード。サンドボックスを使わない | `content.ReflexCard` |
| セット | 1 回に解くドリルの組（既定 10 問）。1 セット = 1 学習環境 | `drill_set_items` |
| シナリオ | 障害対応や NAS の長い課題。ヒント Lv1〜3 とクイズを持つ | `content.Scenario` |
| 辞書項目 | コマンドやキー操作の解説カード | `content.DictionaryEntry` |
| 学習セッション | 学習環境 1 つと、その利用期間 | `session.Session` |
| 学習環境（サンドボックス） | ドリルは Docker コンテナ、シナリオは Incus コンテナ | `sandbox.Runtime` |
| ボックス | Leitner 方式の習熟段階 1〜5 | `srs.Progress.Box` |

## 2. 教材（`content`）

- ID は小文字ケバブケース 3〜64 文字、難易度 1〜5。
- スクリプトは shebang と `set -eu` を必須、64KiB 以下、NUL 文字禁止。
- 状態: `ready`（出題する）/ `draft`（出題しない）。ドリルの既定は `ready`、シナリオの既定は `draft`（実 Incus で品質ゲートを通してから `ready` にする）。`ready` には誤答スクリプト（ドリルは `wrong_script`、シナリオは `wrong.sh`）が必須。
- `ready` のドリルは模範解答（`solution_script`）が必須。品質ゲート（改訂計画 §7.2）に使う。
- `core: true` のドリルは「実務でよく使う」もので、新問として先に出す。クラスの基準は [仕様](../specs/feature-specs/20261225-drill-classes.md) にあり、`content_quality_test.go` が初級の模範解答を検査する。
- 反射カードは `accept`（正解。先頭が見本）と `reject`（ありがちな間違い）を持ち、読み込み時に「accept はすべて正解、reject はすべて不正解」を確かめる。比較は `cmdline` がオプションの順番やまとめ書きをそろえて行い、入力を実行することはない。
- シナリオは `privileged: true` のときだけブロックデバイスを要求できる。Docker を使う教材は特権もデバイスも要求できない。
- `related_docs` は実在する辞書項目 ID でなければならない（カタログ全体で照合）。

## 3. 間隔反復（`srs`）

| 結果 | 次のボックス | 次回出題 |
|---|---|---|
| きれいな正解（1 回目で合格・ヒントなし・目安時間内） | +1（最大 5） | ボックスに応じて 1 / 2 / 5 / 14 / 30 日後 |
| それ以外の正解（再挑戦・ヒント使用・時間超過） | 据え置き | 2 日後 |
| 不正解・スキップ | 1 に戻す | 1 日後 |

セットの組み方（`srs.ComposeSet`）は決定的です。

候補は選んだクラスのドリルだけです。

1. 期限が来た復習を約 70%（弱いボックスから、同じなら期限の古い順）
2. 未出題の新問を約 30%（易しい順、`core` を先に、カテゴリを順番に回す）
3. どちらかが足りなければもう一方で埋め、それでも足りなければ期限前の復習（前に解いてから長い順）で埋める

反射カード（`srs.ApplyReflex`）は、目安の時間（2 秒 + 模範解答 1 文字 0.3 秒）内に、見ずに 3 回続けて正解すると「反射」になり、ドリルと同じ間隔（2 / 5 / 14 / 30 日）で復習に出ます。間違えるか答えを見ると連続は 0 に戻ります。見ずに正解した分は今日の本数に数えます。

## 4. 学習セッション（`session`）

```mermaid
stateDiagram-v2
  [*] --> provisioning
  provisioning --> running
  provisioning --> failed
  running --> resetting
  resetting --> running
  resetting --> failed
  running --> terminating
  resetting --> terminating
  provisioning --> terminating
  failed --> terminating
  failed --> terminated
  terminating --> terminated
  terminating --> failed
  terminated --> [*]
```

- 種類（`Mode`）: `drill` / `scenario` / `sandbox`（辞書の自由練習）。
- 終了理由（`EndReason`）: `user`、`replaced`（新しいセッションを始めた）、`idle_timeout`、`max_lifetime`、`completed`、`error`、`reconciled`（起動時の突合）。
- 1 ユーザーにつき稼働中のセッションは 1 つ。新しく始めると前のものは `replaced` で終了する。
- セッション ID は 128 ビットの乱数（16 進 32 桁）。コンテナ名は `lg-` + 20 桁の 16 進。

## 5. 学習環境の境界（`sandbox`）

```go
type Runtime interface {
    Kind() string
    Create(ctx, Spec) (Ref, error)
    Exec(ctx, Ref, ExecRequest) (ExecResult, error)
    Shell(ctx, Ref, ShellRequest) (Shell, error)
    Snapshot(ctx, Ref, name) error
    Restore(ctx, Ref, name) error
    Destroy(ctx, Ref) error            // 既に無くても成功
    List(ctx) ([]Ref, error)           // 自分が作ったものだけ（ラベルで判定）
    Ping(ctx) error
}
```

- 自分が作ったコンテナには `io.linuxgym.app=linuxgym` と `io.linuxgym.session=<ID>` を付ける（Incus では `user.io.linuxgym.*`）。
- 学習者のユーザーは `ubuntu`（uid 1000）。採点は root で stdin 経由（ADR-0006）。

## 6. 永続化（`src/infrastructure/sqlite`）

| テーブル | 内容 |
|---|---|
| `users` / `auth_sessions` / `login_failures` | 利用者（役割 `admin`/`user`、表示名、初回パスワード変更が必要かどうか。0002 で追加）、ログイン（トークンのハッシュ）、失敗記録 |
| `content_items` | 読み込んだ教材の ID・種類・ハッシュ・廃止日時 |
| `lab_sessions` | 学習セッションと状態 |
| `drill_set_items` / `drill_progresses` | セットの中身、ドリルごとの習熟（ボックス・次回日時・最速時間） |
| `reflex_progresses` | 反射カードごとの連続成功・ボックス・最短時間（0004 で追加。`users.drill_level` も同時に追加） |
| `scenario_runs` / `scenario_completions` | シナリオの進行（ヒント段階・合否・クイズ）と完了記録 |
| `attempt_logs` | 採点 1 回ごとの記録 |
| `daily_stats` | 日ごとの集計（設定したタイムゾーンで区切る） |
| `audit_events` | 監査ログ（UPDATE 禁止のトリガー付き） |
| `loop_allocations` | loop デバイスの割当（主キーで排他） |
| `schema_migrations` | 適用済みマイグレーションとチェックサム |
