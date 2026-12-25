# Linux Gym（Linux Dojo）エンタープライズ水準 改訂計画書

- 版数: 2.0.0（原計画 `docs/linux_dojo.md` v1.0.0 を改訂）
- 作成日: 2026-12-20
- 状態: 承認待ち（PR で提案）
- 対象: 単一ホスト（OCI Ampere A1 / Ubuntu 24.04 LTS）で動く個人用 Linux 実践学習プラットフォーム

本書は「何を作るか」（プロダクトの意図）は原計画のまま維持し、「どう作り・どう運用するか」をエンタープライズ水準に引き上げたものです。原計画の 3 モード（千本ノック・シナリオケース・実戦辞書）、本物の Linux 環境で採点する方針、Tailscale 閉域運用、省リソースという設計思想はすべて引き継ぎます。

---

## 1. 前提の事実確認（2026-12-20 時点）

計画の前提になっている技術を、改訂前に確認しました。

| 項目 | 確認結果 | 計画への影響 |
|---|---|---|
| Laravel Go | 2026-12-02 に初ベータ（v0.1.0）公開。12-16 に v0.4.0、週1ペースでリリース、v0.4.0 には破壊的変更あり。安定版は 2027-01-04 が「目標」（確約ではない） | 本番の土台にするには時期尚早。中核を非依存にする（ADR-0001） |
| Go 1.27 | 2026-08 リリース済み。1.27.4 以前は標準ライブラリ（net/http・encoding/json）に既知の脆弱性（GO-2026-7038/7049/7051/7052、1.27.5 で修正） | 採用。go.mod で 1.27.5 以上を必須にし、古いツールチェーンでのビルドを拒否 |
| Docker Engine 29 | API 最小バージョン 1.44 | API v1.44 に固定（Engine 25 以降と互換） |
| moby の Go クライアント | `github.com/moby/moby/client` は v0.6 系（1.0 未満） | 依存せず、安定した REST API を直接利用（ADR-0003） |
| Incus | REST API `/1.0` は安定 | 同上、REST を直接利用 |
| 非特権コンテナでの mdadm / ブロックデバイスのマウント | 不可（カーネル上の特権操作） | 原計画の NAS/RAID シナリオは特権コンテナが必須。既定で無効化（ADR-0005） |
| ホスト側 mdadm の自動組み立て | udev の incremental assembly がループデバイス上の RAID メタデータを検出してホスト側で組み立てる | `AUTO -all` 設定と、保持中デバイスの隔離を必須化 |
| Incus スナップショット | パススルーした unix-block デバイスの中身は含まれない | ブロックデバイスを使うシナリオのリセットは「再構築」に変更 |
| OCI A1 の入れ子仮想化 | 利用不可（原計画の記述どおり） | VM による隔離は選べないため、上記の特権制御で補う |

参考: [Introducing Laravel for Go](https://laravel.com/blog/introducing-laravel-for-go) / [Laravel Go beta v0.4.0](https://tech-insider.org/laravel-go-beta-v0-4-0-14-days-pre-1-0-breaking-changes/) / [Go 1.27 Release Notes](https://go.dev/doc/go1.27)

## 2. 原計画からの変更点と理由

| # | 原計画 | 改訂後 | 理由 | 記録 |
|---|---|---|---|---|
| 1 | Laravel Go 単一モノリス | Go 標準ライブラリ（`net/http`）のモノリス。ドメイン・サンドボックス・採点・SRS はフレームワーク非依存 | ベータ版の破壊的変更が週単位で入る。中核を守り、1.0 後に HTTP 層だけ載せ替え可能にする | ADR-0001 |
| 2 | Inertia.js | React + TypeScript の SPA（Vite）を Go バイナリに埋め込み、JSON API で通信 | #1 に連動。画面仕様（2ペイン・補助キーバー・辞書ドロワー・PWA）は同じ | ADR-0002 |
| 3 | Docker SDK / Incus SDK | 自前の最小クライアントで安定 REST API を直接利用 | 依存の削減（サプライチェーン）と 1.0 未満ライブラリの回避 | ADR-0003 |
| 4 | アプリを Docker コンテナで動かし docker.sock をマウント | ホスト上の systemd サービス（専用ユーザー・強いサンドボックス設定）。ソケット権限は root 相当と明記して受容 | ソケットのマウントでもグループ所属でも root 相当は同じ。systemd の方が権限を細かく絞れ、loop デバイスの扱いも単純 | ADR-0004 |
| 5 | NAS/RAID シナリオを通常の Incus コンテナで | 特権コンテナが必須。既定は無効（`LINUXGYM_ALLOW_PRIVILEGED_SCENARIOS=false`）、有効化は専用ホスト前提 | 特権コンテナの root はホストの root。学習用でも明示的なリスク受容が必要 | ADR-0005 |
| 6 | 採点スクリプトを一時ファイルで流し込み | 標準入力で bash に渡し、ファイルを一切作らない。環境変数をリセットし PATH を固定 | 学習者がファイル作成を監視して読む競合を根絶。dotfile/alias による採点の改ざんも防ぐ | ADR-0006 |
| 7 | ドリル用 Docker の制限（memory/cpus/pids/network=none） | 加えて CapDrop ALL + 最小追加、読み取り専用ルート、tmpfs（/tmp 等は noexec）、ログ無効、OOM 優先度、ulimit | 多層防御。sudo・chmod・chown は学習に必要なので最小権限で残す | ADR-0004 |
| 8 | CI（`|| true` 付き） | 失敗が必ず赤になる CI。単体・統合・E2E・教材品質ゲート・静的解析・脆弱性・シェル検査 | 旧 Makefile は構文エラーで動いておらず、CI は常に緑だった（偽の合格） | §7 |
| 9 | 教材は YAML だけ | 各ドリルに模範解答（solution）を必須化。CI で「未回答なら不合格・模範解答なら合格・リセットで元に戻る」を全問検証 | 採点の誤合格・誤不合格を出荷前に止める | §7.2 |
| 10 | 認証は「自分専用」で軽め | Tailscale に加え、アプリ側でもパスワード認証・CSRF・総当たり対策・監査ログ | 多層防御。tailnet 内の別端末の侵害も想定 | 脅威モデル |
| 11 | 復旧・監視の記述なし | 起動時の突合（孤児コンテナ削除）、定期回収、バックアップと整合性検査、ヘルスチェック、メトリクス | 単一ホストでも「落ちても戻る」「壊れたら気づく」を保証 | §5・§6 |

## 3. 非機能要件（目標値）

| 区分 | 目標 | 実現手段 |
|---|---|---|
| 可用性 | 単一ホスト。プロセス障害は 5 秒で自動再起動 | systemd `Restart=on-failure` |
| 復旧 | RPO 24 時間 / RTO 30 分 | 日次 `VACUUM INTO` バックアップ（整合性検査つき・14 世代）、手順は runbook |
| 性能 | 問題切替 p95 1 秒以内、ドリル環境起動 p95 3 秒以内 | 1 セット 1 コンテナ、問題間はプロセス停止と作業領域の初期化のみ。2026-12-21 に GitHub の amd64・arm64 ランナーで計測：ドリル環境起動 p95 156 ms / 99 ms、正解して次の問題へ p95 129 ms / 77 ms、3 人同時でも起動 p95 352 ms / 194 ms（docs/operations/performance.md）。OCI A1 実機は未計測 |
| 容量 | 同時セッション既定 2（設定可）、ドリル 1 セッション 256MiB/1CPU/128pids | 上限超過は 503 + Retry-After |
| 隔離 | 学習環境からホスト・他セッション・ネットワークに到達できない | §4 |
| 監査 | 認証・セッション・採点・管理操作を追記専用で 400 日保持 | DB トリガーで UPDATE 禁止 |
| 再現性 | 同じ commit から同じバイナリ。依存はすべて固定 | `-trimpath`、`go.sum`、`package-lock.json`、ベースイメージは digest 固定、Actions は SHA 固定 |
| 観測性 | 障害を数分以内に検知できる | `/healthz`・`/readyz`、Prometheus 形式メトリクス、JSON 構造化ログ（journald） |

## 4. アーキテクチャ

```mermaid
graph TB
  subgraph Client["ブラウザ / PWA"]
    UI["React SPA + xterm.js"]
  end
  subgraph Host["OCI A1 / Ubuntu 24.04"]
    TS["tailscale serve (HTTPS 終端)"]
    subgraph App["linuxgym.service (User=linuxgym, 強いsystemd制限)"]
      HTTP["interface: JSON API / WS ターミナル / SPA 配信"]
      APP["application: 認証・ドリル・シナリオ・回収・突合"]
      DOM["domain: 教材・SRS・セッション状態機械・サンドボックス境界"]
      INF["infrastructure: SQLite / Docker API / Incus API / loop プール / メトリクス"]
      HTTP --> APP --> DOM
      APP --> INF
    end
    DB[("SQLite WAL\n/var/lib/linuxgym")]
    D["dockerd\n(ドリル・辞書サンドボックス)"]
    I["incusd\n(シナリオ。既定は無効)"]
    L["loop10-19\n(NAS 用。既定は未使用)"]
    TS --> HTTP
    INF --> DB
    INF -->|"unix socket / API v1.44"| D
    INF -->|"unix socket / REST 1.0"| I
    I -.->|"特権シナリオ有効時のみ"| L
  end
  UI <-->|"HTTPS / WSS (tailnet 内のみ)"| TS
```

- レイヤー依存は `interface → application → domain`、`application → infrastructure` は `ports` 経由（DDD ルールどおり）。
- 詳細は [`docs/architecture.md`](../architecture.md)、API は [`docs/api-spec.md`](../api-spec.md)、モデルは [`docs/domain-model.md`](../domain-model.md)。

### 4.1 サンドボックスの隔離設計（要点）

| 対策 | ドリル（Docker） | シナリオ（Incus） |
|---|---|---|
| ネットワーク | なし（`NetworkMode=none`） | NIC なし（プロファイル空） |
| 権限 | CapDrop ALL + CHOWN/DAC_OVERRIDE/FOWNER/FSETID/KILL/SETUID/SETGID/AUDIT_WRITE | 非特権（NAS のみ特権・既定無効） |
| ファイルシステム | ルート読み取り専用、書ける場所は tmpfs（容量上限つき） | ルートディスク容量上限（btrfs/zfs プール前提） |
| 資源 | memory=swap 上限、CPU、pids、nofile、fsize | limits.memory/cpu/processes |
| 痕跡 | ログドライバ none、`io.linuxgym.*` ラベル | `user.io.linuxgym.*` 設定キー |
| 採点 | stdin 経由・環境リセット・タイムアウトはコンテナ内 `timeout` で確実に停止 | 同左 |

## 5. 信頼性・復旧

1. **状態機械**: セッションは `provisioning → running ⇄ resetting → terminating → terminated`（`failed` は破棄対象）。許可されない遷移はエラー。
2. **冪等な破棄**: 破棄の前に `terminating` を永続化し、コンテナ削除を確認してから `terminated` にする。途中で落ちても回収処理が再実行する。
3. **起動時の突合**: DB とコンテナ実体を照合し、(a) 実体のない稼働セッションを閉じ、(b) 所有者のいない `linuxgym` ラベル付きコンテナを削除し、(c) 解放漏れの loop 割当を戻す。実装は `Service.Reconcile`。
4. **回収（Reaper）**: 1 分ごとに、無操作 30 分・開始後 4 時間・破棄失敗の再試行を処理。さらに「稼働中なのにコンテナが停止・消失している」セッション（Docker の再起動や OOM の後）を閉じる。コンテナ一覧が取れないときは何も閉じない。期限切れのログインと失敗記録も掃除。
5. **再起動でセッションを失わない**: 通常停止ではコンテナを残し、起動時の突合で再接続できる状態に戻す。
6. **バックアップ**: `linuxgym backup`（`VACUUM INTO` → 整合性検査 → 14 世代保持）を systemd timer で毎日実行。復元手順は runbook §7。
7. **マイグレーション**: 前方のみ・連番・チェックサム検証。適用済みファイルの改変と、バイナリより新しいスキーマ（ダウングレード）は起動拒否。

## 6. 可観測性

- **ログ**: JSON 構造化ログ（request_id・route・status・所要時間・IP）。秘密情報・パスワード・トークンは出力しない。
- **メトリクス**（`127.0.0.1:9464/metrics`）: HTTP リクエスト数/遅延、セッション開始/終了（理由別）/失敗、稼働中セッション数、サンドボックス作成時間、採点結果、ログイン結果、容量超過、監査書き込み失敗、loop 隔離数。
- **ヘルス**: `/healthz`（生存）、`/readyz`（DB・Docker・有効なら Incus）。
- **推奨アラート**: `linuxgym_session_failures_total` の増加、`linuxgym_audit_write_failures_total > 0`、`/readyz` 失敗が 5 分継続、`linuxgym_login_total{outcome="rate_limited"}` の急増。

## 7. テスト戦略と品質ゲート

### 7.1 テストの層

| 層 | 場所 | 内容 | CI |
|---|---|---|---|
| 単体 | `tests/unit` | SRS、教材検証、設定、マイグレーション改ざん検知、監査の追記専用、loop 割当の排他、Docker 設定の硬化、出力サニタイズ、メトリクス、HTTP 防御（CSRF/Origin/Cookie/CSP/SPA）、業務フロー（偽ランタイム）、Incus プロトコル | 必須（race 検出つき） |
| 統合 | `tests/integration` | 実 Docker で隔離の実証（ネットワークなし・ルート読み取り専用・mknod 不可・sudo 可）、タイムアウトで確実に停止、出力上限、PTY | 必須 |
| 教材品質（ドリル） | `tests/integration/content_drills_test.go` | 全 520 ドリルを 4 コンテナで並列実行し、誤合格（未回答・誤答）・誤不合格・リセット不良を検出 | 必須 |
| 教材品質（シナリオ） | `linuxgym scenarios:test`（CI `scenarios` ジョブ） | 実 Incus・btrfs・loop デバイスで全 10 シナリオを学習者と同じアプリ処理で通す（§7.2） | 必須 |
| 実ホスト導入 | `scripts/ci/verify-systemd.sh`（CI `deploy` ジョブ） | `deploy/install.sh` で systemd に導入し、再起動・SIGKILL からの自動復旧・停止/起動・Docker 再起動の影響なし・バックアップ・DB 権限・`systemd-analyze security`（1.7 OK）を確認 | 必須 |
| 実ブラウザ | `tests/browser`（Playwright、CI `deploy` ジョブ） | Chromium / Firefox / WebKit / モバイル（Pixel 7）で、ログイン、端末への入力と出力、模範解答の入力→採点合格、辞書・シナリオ画面、HttpOnly Cookie、再起動後のログイン | 必須 |
| E2E | `tests/e2e` | 実 HTTP + 実 WebSocket 端末 + 実 Docker。ログイン→CSRF 拒否→他人のセッション拒否→端末で解答→採点→次問で作業領域が空→終了で端末切断→ログアウト | 必須 |
| フロント | `web/src/*.test.ts` | 端末プロトコル、補助キーの制御コード、ルーター | 必須 |

### 7.2 教材の品質ゲート（新設）

ready のドリルはすべて次を満たさなければマージできません。

1. 準備直後に採点すると **不合格で、理由を出力する**（誤合格の防止）
2. もっともらしい誤答（`wrong_script`）のあとも **不合格で、理由を出力する**（甘い採点の防止）
3. 模範解答を実行すると **合格する**（誤不合格の防止）
4. 環境リセット後は **再び不合格に戻る**（リセット不良の防止）

あわせて、同じ問題文や同じ setup+verify のドリルは登録できません（水増しの防止）。`make contents-test` で手元でも同じ検証ができます。

ready のシナリオは、`linuxgym scenarios:test` で次を満たさなければマージできません（CI の `scenarios` ジョブ）。

1. 開始直後の採点が理由付きで不合格
2. `wrong.sh`（例: 777 にする、ufw を無効化する、ディスクを作り直す）のあとも不合格
3. リセット直後の採点が、開始直後と **同じ理由で** 不合格（スナップショット復元と再起動で同じ障害に戻る）
4. `solution.sh` のあと合格し、クイズの正解番号が正解と判定され、インスタンスが破棄される

### 7.3 CI/CD とサプライチェーン

- GitHub Actions は commit SHA で固定、`permissions: contents: read`、`persist-credentials: false`。
- `go mod verify` と `go mod tidy -diff`、`npm ci`（ロックファイル厳守）、`npm audit --omit=dev`、`govulncheck`、`staticcheck`、`shellcheck`。
- リリースは `CGO_ENABLED=0 -trimpath` の静的バイナリ（amd64/arm64）と `SHA256SUMS`。インストーラはチェックサム不一致で停止。
- ドリル用イメージのベースは digest 固定。本番設定でも digest 固定を推奨し、未固定は `doctor` が警告。
- イメージ内の apt パッケージは版を固定していない（Ubuntu のセキュリティ更新を取り込むため）。再ビルドで中身が変わりうるので、本番は作ったイメージの digest で固定し、更新時は品質ゲートを通してから切り替える（runbook §6.2）。

## 8. 運用

- 手順書: [`docs/operations/runbook.md`](../operations/runbook.md)（初期構築、ユーザー作成、更新、バックアップ・復元、障害対応、シナリオ有効化）
- 脅威モデル: [`docs/security/threat-model.md`](../security/threat-model.md)
- 事前点検: `linuxgym doctor`（設定、DB 整合性、Docker の seccomp/AppArmor/userns、イメージの有無、Incus、loop、mdadm 自動組み立て無効）

## 9. マイルストーンと完了条件

| フェーズ | 内容 | 完了条件 | 状態 |
|---|---|---|---|
| 0 | 計画改訂・基盤（CI・テスト・運用文書） | CI が全ゲートで緑、本書承認 | 本 PR |
| 1 | 認証・Web ターミナル・ドリル環境 | E2E 合格、隔離テスト合格 | 本 PR（実装・検証済み） |
| 2 | 千本ノック・SRS・辞書 | 300 問以上・各分野 30 問以上がすべて品質ゲート合格、辞書 32 項目 | 実装・検証済み（320 問、#2） |
| 3 | Incus 連携・Ubuntu 障害シナリオ 5 本 | Incus ランナーで全シナリオ品質ゲート合格 → `ready` 化 | 実装・検証済み（CI の実 Incus、#2） |
| 4 | loop プール・NAS シナリオ 5 本 | 特権シナリオの品質ゲート合格、ADR-0005 の受容判断 | 品質ゲートは CI で合格（#2）。本番ホストで有効にするかは所有者の判断 |
| 5 | 運用定着 | 30 日間の無停止運用、バックアップ復元訓練 1 回 | 未着手 |

## 10. 未検証事項（正直な一覧）

2026-12-21 時点で、#1 で未検証だった Incus バックエンド、全シナリオ、特権 NAS シナリオでの mdadm、systemd ユニットの実ホスト起動、実ブラウザでの画面操作、staticcheck / govulncheck は、すべて CI（GitHub Actions の Ubuntu 24.04 ランナー）で実行して合格しています（§7.1）。残っているのは次の項目です。

| 項目 | 状況 | 次の一手 |
|---|---|---|
| OCI A1（arm64）上での実測 | arm64 は GitHub の `ubuntu-24.04-arm` ランナーで、全ドリル・全シナリオ・mdadm・インストール済みサービス・実ブラウザの品質ゲートと計測が合格（docs/operations/performance.md）。OCI Ampere A1 そのものでは未計測 | 初回構築時に本番機で `linuxgym bench` を流し、§3 の目標値と比べる |
| 本番ホストでの特権 NAS シナリオ | CI ランナー（使い捨て）では合格。常設ホストでの長期運用（loop プールの再利用・隔離）は未経験 | 有効化する場合は runbook §5.1 の手順後に品質ゲートを流す。ADR-0005 の受容判断は所有者 |
| 30 日間の無停止運用・復元訓練 | 未着手（フェーズ 5） | 運用開始後に実施 |

## 11. 残存リスクと受容判断

| リスク | 影響 | 対策 | 判断 |
|---|---|---|---|
| Docker/Incus ソケット権限は root 相当 | アプリ乗っ取り = ホスト乗っ取り | tailnet 限定、アプリ認証、固定のコンテナ定義、systemd 制限、監査 | 受容（単一用途ホスト） |
| 学習者は sudo を持つ | コンテナ内の採点を偽装できる | 自己学習なので不正は自分に返るだけ。採点は環境リセット・PATH 固定で誤動作を防ぐ | 受容 |
| Docker userns-remap 未設定時、コンテナ root = ホスト uid 0 | 脱出時の被害拡大 | `doctor` が警告。runbook で userns-remap を推奨 | 推奨設定で低減 |
| 特権 NAS シナリオ | コンテナ root = ホスト root | 既定無効・専用ホスト前提・ADR で明示 | 有効化時に再判断 |
| Laravel Go への将来移行 | HTTP 層の書き換え | 中核はフレームワーク非依存 | 1.0 後に再評価 |
