# API 仕様

すべて同一オリジン（`LINUXGYM_PUBLIC_ORIGIN`）からのみ利用します。実装: `src/interface/httpapi`。

## 1. 共通

| 項目 | 内容 |
|---|---|
| 認証 | ログインで Cookie `__Host-lg_session`（HttpOnly・Secure・SameSite=Strict・Path=/）。開発時の http では `lg_session` |
| CSRF | GET 以外は `Origin` が公開オリジンと一致し、かつ `X-CSRF-Token` ヘッダが必要（値はログイン応答と `/api/auth/me` の `csrf_token` で受け取る） |
| リクエスト | `Content-Type: application/json`、64KiB 以下、未知のキーはエラー |
| レスポンス | JSON。`/api` は `Cache-Control: no-store` |
| 相関 ID | 応答ヘッダ `X-Request-Id`（ログにも同じ値） |

### エラー形式

```json
{ "error": { "code": "invalid_state", "message": "人が読める説明" } }
```

| HTTP | code | 意味 |
|---|---|---|
| 400 | `bad_request` | 入力の形式・値が不正 |
| 401 | `unauthorized` / `invalid_credentials` | 未ログイン・期限切れ / 資格情報の誤り |
| 400 | `wrong_current_password` | パスワード変更で現在のパスワードが違う |
| 403 | `bad_origin` / `bad_csrf` / `forbidden` / `feature_disabled` | Origin 不一致 / CSRF トークン不一致 / 権限なし（管理者専用の API を一般ユーザーが呼んだ） / 機能が無効 |
| 403 | `password_change_required` | 仮パスワードのまま。`/api/auth/me`・`/api/auth/logout`・`/api/account/password` 以外は使えない |
| 404 | `not_found` | 存在しない（他人のセッションも 404） |
| 409 | `invalid_state` | 今の状態ではできない操作 |
| 429 | `rate_limited` | ログイン試行の上限（パスワード変更での現在のパスワードの誤りも同じ回数に数える） |
| 502 | `sandbox_failed` | 学習環境の操作に失敗（内部の詳細は返さない） |
| 503 | `capacity` | 同時数の上限。`Retry-After` ヘッダ付き |

## 2. エンドポイント

ログイン不要なのは `/healthz`・`/readyz`・`POST /api/auth/login` と画面の HTML・JS・CSS（ログイン画面を出すだけで、データは含まない）だけです。それ以外はすべてログインが必要で、`/api/admin/*` は管理者だけが使えます（tests/unit/access_test.go がサーバーの経路表を全件たどって確認）。

| メソッド | パス | 説明 |
|---|---|---|
| GET | `/healthz` | 生存確認（認証不要） |
| GET | `/readyz` | DB・Docker・（有効なら）Incus の疎通。`{"ready":bool,"checks":{"名前":"ok"または"fail"}}`、失敗時 503（認証不要、エラー内容はログのみ） |
| POST | `/api/auth/login` | `{"username","password"}` → ユーザー情報と CSRF トークン。Origin 検査あり |
| POST | `/api/auth/logout` | ログアウト（トークン失効） |
| GET | `/api/auth/me` | ログイン中のユーザーと CSRF トークン。ユーザーは `{id, username, display_name, role("admin"/"user"), must_change_password, daily_goal}` |
| POST | `/api/account/password` | `{"current_password","new_password"}`。成功するとそのユーザーの全ログインを失効させ、新しいセッション Cookie と CSRF トークンを返す |
| PUT | `/api/account/profile` | `{"display_name"}`（32 文字まで、制御文字不可、空ならユーザー名を表示） |
| GET | `/api/admin/users` | 管理者のみ。全ユーザーの一覧（パスワードのハッシュは返さない） |
| POST | `/api/admin/users` | 管理者のみ。`{"username","display_name","password","role"}` → 201。作られたユーザーは最初のログインでパスワード変更が必要 |
| GET | `/api/dashboard` | 今日の進捗・連続日数・苦手カテゴリ・84 日分のヒートマップ。`drill_level`（前回選んだクラス）と、クラスごとの集計 `levels[]`（`{level,total,seen,due,avg_box,reflex}`）を含む |
| GET | `/api/sessions/active` | `{"session":{id,mode,status}}`、なければ `{"session":null}`。基礎練習には `practice_lesson` が付く |
| DELETE | `/api/sessions/{id}` | 学習セッションを終了（何度呼んでも同じ結果） |
| POST | `/api/drills/sets` | `{"level":"beginner"/"intermediate"/"advanced"}` のクラスで新しいセットを開始し、選んだクラスを保存（前のセッションは置き換え）。本文なし、または `level` が空なら保存済みのクラス。ほかの値は 400 |
| GET | `/api/drills/sessions/{id}` | セットの状態と今の問題 |
| POST | `/api/drills/sessions/{id}/verify` | 採点。合格なら次の問題を準備、最後なら終了 |
| POST | `/api/drills/sessions/{id}/hint` | ヒントを開く（SRS 上は「ヒント使用」になる） |
| POST | `/api/drills/sessions/{id}/answer` | `{"content_id":"現在の問題ID"}` → `{"content_id","answer"}`。表示だけを行い、SRS 上はヒントを使用した扱い。問題が切り替わっている場合は 409 |
| POST | `/api/drills/sessions/{id}/skip` | スキップ（ボックス 1 に戻る） |
| POST | `/api/drills/sessions/{id}/reset` | 今の問題の環境をやり直す |
| GET | `/api/reflex` | 反射トレーニングの進み具合。クラスごとの枚数（`levels`）とコマンドごとの記録（`commands`） |
| POST | `/api/reflex/rounds` | `{"level"}`（省略時は保存済みのクラス）で 1 ラウンド分（最大 8 枚）のカードを選ぶ。答えは返さない。サーバー側にラウンドの状態は持たない |
| POST | `/api/reflex/cards/{card}/attempts` | `{"variant","input","elapsed_ms"}` → 採点結果（`correct`・`verdict`・`counted`・`fast`・`streak`・`mastered`・`answer`・`explain`・`today_solved`）。`verdict` は `correct` / `needs_sudo` / `wrong_args` / `wrong_shape` / `wrong_command` / `unreadable`。入力は実行せず、文字として比べるだけ |
| POST | `/api/reflex/cards/{card}/reveal` | `{"variant"}` → 答えを表示。連続成功は 0 に戻る |
| GET | `/api/scenarios` | シナリオ一覧と、使えない場合の理由。ナビ教材の有無は `guide_available` |
| POST | `/api/scenarios/{contentId}/start` | `{"mode":"normal"}` または `{"mode":"guide"}` で開始。空のリクエストは通常モード |
| GET | `/api/scenarios/sessions/{id}` | 進行状況。ナビモードでは現在の手順、手順番号、リセット世代、直前の手順の解説を含む |
| POST | `/api/scenarios/sessions/{id}/guide` | `{"step":0,"generation":0,"command":"…"}`。現在の見本と照合し、学習環境で実行。`accepted`、`output`、`message`、更新後の `state` を返す |
| POST | `/api/scenarios/sessions/{id}/hint` | `{"level":1..3}`。順番に開く必要がある |
| POST | `/api/scenarios/sessions/{id}/verify` | 採点。合格でクイズへ |
| POST | `/api/scenarios/sessions/{id}/quiz` | `{"choice":n}`。正解で完了・環境を破棄 |
| POST | `/api/scenarios/sessions/{id}/reset` | 環境を初期状態に戻す |
| GET | `/api/dictionary?q=&category=` | 辞書の検索 |
| GET | `/api/dictionary/{id}` | 辞書項目 |
| POST | `/api/sandbox` | 自由練習用の環境を開始 |
| POST | `/api/practice/{lesson}/start` | 教材を準備した基本・複合練習用の環境を開始。進行中の環境がある場合は、終了を確認した `replace_session_id` が必要。確認時から別の環境に変わった場合は 409 |
| GET | `/ws/terminal/{id}` | Web ターミナル（§3） |

## 3. ターミナル（WebSocket）

接続: `wss://<オリジン>/ws/terminal/{セッションID}`。Cookie 認証、`Origin` が一致しない接続は拒否します。

ナビモードでは、Bash がコマンドの実行を始めたときと、終了したときにテキストフレーム `{"type":"guide","guide":{"state":…,"accepted":…,"message":…,"command_feedback":…}}` が届きます。`command_feedback` の項目は `command`、`explanation`、`status` (`running`、`passed`、`failed`、`other`) です。終了後は `exit_code` も届きます。`accepted` が `true` のときにナビが次へ進みます。画面出力はバイナリフレームで受信します。

### クライアント → サーバー（テキストフレーム、JSON）

| type | 項目 | 説明 |
|---|---|---|
| `resize` | `cols`, `rows` | 端末サイズ。**接続直後の最初のメッセージは必ず resize** |
| `input` | `data` | キー入力（1 回 16KiB まで） |
| `ping` | なし | 生存確認。`{"type":"pong"}` が返る |

### サーバー → クライアント

- **バイナリフレーム**: 端末の出力（PTY のバイト列そのまま）
- **テキストフレーム**: `{"type":"status","state":"...","message":"..."}` または `{"type":"pong"}`

### 制限と切断

- 1 フレーム 64KiB まで。サーバーは 25 秒ごとに ping、クライアントから 90 秒何も届かなければ切断。
- 1 セッションで同時に開けるシェルは 3 つまで。
- 接続中は 30 秒ごとにセッションの最終操作時刻を更新する（無操作による回収を防ぐ）。

| close code | 意味 | 再接続 |
|---|---|---|
| 4000 | シェルが終了した | 可 |
| 4401 | 未ログイン、または仮パスワードのまま | 不可 |
| 4404 | セッションがない | 不可 |
| 4409 | セッションが稼働中でない | 不可 |
| 4429 | シェルの同時数の上限 | 不可 |
| 4500 | サーバー側のエラー | 可（指数バックオフ、最大 10 秒間隔） |

## 4. メトリクス

`LINUXGYM_METRICS_LISTEN`（既定 `127.0.0.1:9464`、`off` で無効）の `/metrics` に Prometheus テキスト形式で出します。一覧は改訂計画 §6。
