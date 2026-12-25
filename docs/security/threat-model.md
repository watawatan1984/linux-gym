# 脅威モデル（Linux Gym）

- 対象版: 改訂計画 2.0.0
- 手法: 資産と信頼境界を洗い出し、STRIDE で脅威を列挙し、対策と残存リスクを記録する
- 見直し: 機能追加・依存更新・シナリオ有効化のたびに更新する

## 1. 資産

| 資産 | 重要度 | 理由 |
|---|---|---|
| ホスト（root 権限） | 最高 | Docker/Incus ソケット経由で到達できると全体が乗っ取られる |
| 学習履歴 DB（SQLite） | 高 | 本人の学習記録。失うと復旧不能 |
| ログイン資格情報・セッショントークン | 高 | なりすましにつながる |
| 監査ログ | 中 | 不正の追跡に必要 |
| 教材（スクリプト・正解） | 中 | 改ざんされると誤採点や任意コマンド実行につながる |

## 2. 信頼境界

```mermaid
graph LR
  B["ブラウザ"] -- "B1: tailnet / HTTPS" --> TS["tailscale serve"]
  TS -- "B2: loopback" --> APP["linuxgym（linuxgym ユーザー）"]
  APP -- "B3: unix socket（root 相当）" --> D["dockerd / incusd"]
  D -- "B4: コンテナ境界" --> C["学習環境（学習者が sudo を持つ）"]
  ADM["管理者（sudo）"] -- "B5: linuxgym-admin" --> APP
  REPO["GitHub / CI"] -- "B6: リリース成果物" --> ADM
```

- B4 の内側は **信頼しない**。学習者は自分の環境で root になれる前提で設計する。
- B3 を越える操作はアプリのコードに固定された定義だけで行い、リクエストの内容でコンテナ設定を変えられないようにする。

## 3. 脅威と対策

| ID | 種別 | 脅威 | 対策 | 検証 |
|---|---|---|---|---|
| T1 | Spoofing | tailnet 内の別端末や侵害された端末からのなりすまし | アプリ内パスワード認証（bcrypt cost 12、12〜72 文字）、`__Host-` Cookie（HttpOnly・Secure・SameSite=Strict）、トークンは SHA-256 で保存、無操作・絶対の有効期限 | `tests/unit/httpapi_test.go`、`app_test.go` |
| T2 | Spoofing | パスワード総当たり | ユーザー単位・IP 単位の失敗回数制限、存在しないユーザーでもダミーハッシュで比較して応答時間を揃える | `TestLoginRateLimit`（E2E） |
| T3 | Tampering | CSRF（別サイトからの操作） | 変更系は Origin 一致と `X-CSRF-Token`（定数時間比較）を必須、SameSite=Strict | `httpapi_test.go` |
| T4 | Tampering | WebSocket の別オリジン接続（CSWSH） | WS 接続時に Origin を検査、未ログインは 4401 で切断 | `httpapi_test.go`、E2E |
| T5 | Elevation | 学習環境からホストへの脱出 | ADR-0004 の硬化（ネットワークなし・CapDrop ALL・読み取り専用ルート・資源上限・特権拒否）、userns-remap 推奨、`doctor` で seccomp/AppArmor を確認 | `tests/integration/docker_runtime_test.go` |
| T6 | Elevation | 他人の学習環境への接続 | セッション ID は 128 ビット乱数、すべての操作で所有者を検査、他人のセッションは 404 相当で拒否 | `app_test.go`、E2E |
| T7 | Tampering | 学習者による採点の偽装 | 採点スクリプトは stdin 経由・環境リセット（ADR-0006）。学習者は sudo を持つため完全な防止は不可能 | 受容（自己学習のため） |
| T8 | DoS | フォーク爆弾・メモリ食い・ディスク埋め | pids・memory=swap・tmpfs 容量・fsize・nofile の上限、同時セッション上限、作成の並列数制限 | `docker_runtime_test.go` |
| T8a | Elevation | 学習環境に入れた git・curl・ssh（クライアントとサーバー）の悪用 | コンテナはネットワークなしのまま（ループバックだけ）で外には届かない。sshd は設問の準備スクリプトが学習者の権限で 2222 番に起動し、鍵はそのつど作る。イメージに含まれるホスト鍵は作成時に消す | `docker_runtime_test.go`、`make contents-test` |
| T8b | Tampering | 反射トレーニングの入力欄からのコマンド実行 | 入力は文字列として比べるだけで、サーバーでも学習環境でも実行しない。長さの上限と、任意の入力で異常終了しないことの検査（ファジング）あり | `cmdline_test.go` |
| T9 | DoS | 端末への大量入力・巨大フレーム | WS 読み取り上限 64KiB、入力 1 回 16KiB、シェル同時数 3、無応答 90 秒で切断 | `httpapi_test.go` |
| T10 | Info. disclosure | 採点出力経由の端末エスケープ注入・内部情報の漏えい | 出力 16KiB 打ち切り、ANSI・制御文字の除去、502 応答は内部エラーを隠す | `infra_test.go` |
| T11 | Info. disclosure | ログ・画面への秘密情報の露出 | パスワード・トークンはログに出さない、`make slack-check` は値を表示しない、`.env` は読まない | コードレビュー |
| T12 | Tampering | 教材 YAML の改ざん・悪意ある教材 | 教材は root 所有・読み取り専用で配置、厳格な YAML 読み込み（未知キー拒否・シンボリックリンク拒否・1MiB 上限）、CI で全ドリルを品質ゲートに通す | `content_test.go`、`content_drills_test.go` |
| T13 | Tampering | DB スキーマの改ざん・ダウングレード | マイグレーションのチェックサム検証、新しいスキーマでの起動拒否、監査テーブルは UPDATE 禁止トリガー | `infra_test.go` |
| T14 | Repudiation | 操作の否認 | ログイン・セッション・採点・管理操作を監査ログに記録（追記専用・400 日保持） | `infra_test.go` |
| T15 | Tampering | サプライチェーン（依存・Actions・ベースイメージ） | `go.sum`・`package-lock.json`、Actions は SHA 固定、ベースイメージは digest 固定、`govulncheck`・`npm audit`、リリースは SHA256SUMS 検証 | CI |
| T16 | Elevation | NAS シナリオの特権コンテナ | 既定無効、専用ホスト前提、mdadm 自動組み立て無効化、loop プールの排他と隔離（ADR-0005） | `doctor`、`infra_test.go` |
| T17 | DoS | ホスト側 mdadm が学習用ディスクを掴む | `AUTO -all`、割当前の holders 検査、使用中デバイスの隔離 | `doctor`、`infra_test.go` |
| T18 | Info. disclosure | セキュリティヘッダの欠如による XSS・クリックジャッキング | CSP（`default-src 'self'`）、`X-Frame-Options: DENY`、nosniff、`Referrer-Policy: no-referrer`、COOP/CORP、HTTPS 時 HSTS、`innerHTML` 不使用 | `httpapi_test.go` |
| T19 | Elevation | 一般ユーザーが管理機能（ユーザー追加・一覧）を使う | 役割（admin / user）をサーバー側で検査。経路はすべて公開・ログイン・管理者・端末の区分付きの 1 つの表から登録し、区分のない経路は作れない。拒否は監査ログに `denied` で残す | `tests/unit/access_test.go`、ブラウザ E2E |
| T20 | Spoofing | 初期パスワード・仮パスワードの漏えい | 初期管理者のパスワードは install.sh 実行時に端末か標準入力で渡し、リポジトリ・引数・ログ・設定ファイルに残さない（CI は実行ごとの使い捨て値）。管理者が作るユーザーも含め、仮パスワードのままでは API と端末を使えず、最初のログインで変更が必要 | `account_test.go`、`access_test.go`、E2E、CI の journal 検査 |
| T21 | Spoofing | 盗まれたセッションでのパスワード変更・居座り | 変更には現在のパスワードが必要（ログインと同じ回数制限）。変更時に本人の全セッションを失効させ、新しいトークンと CSRF トークンを発行 | `account_test.go` |
| T22 | Spoofing | 表示名で別人や管理者を装う | 表示名は 32 文字まで、制御文字と見えない書式文字（文字の向きの上書きなど）を拒否。画面ではユーザー名も併記（ヘッダーのツールチップ、マイページ、ユーザー一覧） | `account_test.go` |

## 4. 残存リスク

| リスク | 受容の理由 | 見直し条件 |
|---|---|---|
| Docker/Incus ソケットは root 相当（ADR-0004） | 学習環境を作る以上避けられない。単一用途ホストで運用する | 複数利用者に開放する場合はアプリとコンテナ実行を別ホストに分離 |
| 採点の偽装（T7） | 本人の学習が損なわれるだけ | ランキング等の他者比較を導入する場合 |
| カーネル脆弱性によるコンテナ脱出 | OS の自動更新と userns-remap で低減 | 重大な CVE 公開時は即時パッチ |
| 特権 NAS シナリオ（有効化時） | 既定無効 | 有効化前に所有者が判断 |

## 5. 運用上の前提

- アプリは `127.0.0.1` にのみ待ち受け、公開は `tailscale serve` で行う。Funnel（インターネット公開）は使わない。
- ホストのファイアウォールで 8080・9464 を外部に開けない。
- 管理コマンドは `sudo linuxgym-admin ...` でのみ実行する。
