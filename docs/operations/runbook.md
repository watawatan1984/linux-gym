# 運用手順書（runbook）

対象: Ubuntu 24.04 LTS の単一ホスト（OCI Ampere A1 想定）。すべて root または sudo で実行します。
アプリの管理コマンドは必ず `sudo linuxgym-admin <コマンド>` で実行します（サービスと同じユーザー・同じ設定で動きます）。

## 1. 全体像

| 部品 | 場所 |
|---|---|
| バイナリ | `/usr/local/bin/linuxgym` |
| 設定 | `/etc/linuxgym/linuxgym.env`（root:linuxgym 0640） |
| DB | `/var/lib/linuxgym/linuxgym.db`（linuxgym 0600、WAL） |
| 教材 | `/opt/linuxgym/contents`（root 所有・読み取り専用） |
| バックアップ | `/var/backups/linuxgym`（linuxgym 0700、14 世代） |
| サービス | `linuxgym.service`、`linuxgym-backup.timer`（毎日 03:30）、NAS 有効時のみ `linuxgym-loopdev.service` |
| ログ | `journalctl -u linuxgym`（JSON 構造化ログ） |
| メトリクス | `curl -s 127.0.0.1:9464/metrics` |

## 2. ホストの準備

1. OS を更新し、自動セキュリティ更新を有効にする: `apt update && apt full-upgrade -y && apt install -y unattended-upgrades`
2. Docker Engine を Docker 公式の apt リポジトリから入れる（Engine 25 以降が必要。API v1.44 を使う）。
3. **推奨**: Docker の userns-remap を有効にする。`/etc/docker/daemon.json` に `{"userns-remap": "default"}` を書いて `systemctl restart docker`。コンテナ内の root がホストの一般ユーザーに割り当てられ、脱出時の被害が小さくなります。
4. Tailscale を入れて tailnet に参加させる。
5. ファイアウォールで 8080・9464 を外に開けない（既定で loopback のみ待ち受けます）。

## 3. 初回インストール

1. リリース成果物（`linuxgym-linux-arm64` と `SHA256SUMS`）とリポジトリを展開する。
2. ドリル用イメージを作り、digest を控える:
   ```bash
   docker build -t linuxgym-drill:$(date +%Y%m%d) images/drill
   docker image inspect --format '{{.Id}}' linuxgym-drill:$(date +%Y%m%d)
   ```
   ローカルで作ったイメージは `sha256:...` の ID で指定します（例: `LINUXGYM_DRILL_IMAGE=sha256:0123...`）。レジストリに置く場合は `名前@sha256:...` で指定します。
3. インストーラを実行する（初回は設定ファイルを作って止まります）:
   ```bash
   sudo ./deploy/install.sh --binary dist/linuxgym-linux-arm64
   ```
4. `/etc/linuxgym/linuxgym.env` を編集する。最低限 `LINUXGYM_PUBLIC_ORIGIN`（例: `https://dojo.<tailnet名>.ts.net`）と `LINUXGYM_DRILL_IMAGE` を設定。
5. もう一度インストーラを実行する。マイグレーション → `doctor` → サービス起動まで進みます。
6. Tailscale で公開する（tailnet 内だけに HTTPS で公開。Funnel は使わない）:
   ```bash
   sudo tailscale serve --bg --https=443 http://127.0.0.1:8080
   ```
7. 確認:
   ```bash
   curl -fsS http://127.0.0.1:8080/readyz
   sudo linuxgym-admin doctor
   systemd-analyze security linuxgym.service   # 目安: "OK" 以上
   ```

## 4. ユーザー管理

アカウントは「管理者」と「一般ユーザー」の 2 種類です。ユーザーの追加は、管理者が画面の「マイページ → ユーザー管理」から行います。一般ユーザーは自分の表示名とパスワードだけを変更できます。

### 4.1 最初の管理者

管理者がまだいないとき、`install.sh` が最初の管理者を作ります。ユーザー名は環境変数で渡し、パスワードは端末で入力します（画面に表示されず、リポジトリ・コマンドライン・ログ・設定ファイルのどこにも残りません）。

```bash
sudo LINUXGYM_INITIAL_ADMIN_USER=管理者のユーザー名 ./deploy/install.sh --binary dist/linuxgym-linux-arm64
# → Password: / Repeat: と聞かれる（12〜72 文字）
```

- このパスワードは仮のものです。最初にログインすると、ほかの画面を開く前に新しいパスワードへの変更を求められます。
- 管理者がすでにいれば、install.sh は何もしません（何度実行しても 1 人のまま）。
- 環境変数を付けずに端末から実行すると、ユーザー名も聞かれます。端末がなく、ユーザー名もなければ作らずに案内だけ出します。
- 自動化する場合に限り、パスワードを `LINUXGYM_INITIAL_ADMIN_PASSWORD` で渡せます（`sudo --preserve-env=LINUXGYM_INITIAL_ADMIN_USER,LINUXGYM_INITIAL_ADMIN_PASSWORD ...`）。install.sh は最初にこの変数を環境から消し、パスワードは標準入力だけで渡します。CI はこの方法で、実行ごとに使い捨てのパスワードを作っています。

後から作る場合は次のとおりです（管理者がいるときは何もしません）。

```bash
sudo linuxgym-admin user:bootstrap-admin 管理者のユーザー名
```

### 4.2 コマンドでの操作（サーバー上）

```bash
sudo linuxgym-admin user:list                      # 一覧（ROLE と、new-pw = 初回のパスワード変更待ち）
sudo linuxgym-admin user:create -admin NAME        # 管理者を追加（-must-change で初回変更を強制）
sudo linuxgym-admin user:create NAME               # 一般ユーザーを追加
sudo linuxgym-admin user:passwd NAME               # パスワードを再設定。既存のログインはすべて無効になる
```

パスワードを引数で渡す方法はありません（シェル履歴やプロセス一覧に残るため）。自動化する場合だけ標準入力から渡せます。

ユーザー名は 3〜32 文字の英数字と `. _ -` で、大文字小文字を区別せずに一意です（`Admin` と `admin` は同じ人）。表示上は登録したとおりの大文字小文字で出ます。

### 4.3 画面での操作と、守られていること

| 操作 | できる人 | 仕組み |
|---|---|---|
| ユーザー追加 | 管理者 | 仮パスワードで作られ、本人は最初のログインで変更が必要 |
| パスワード変更 | 本人 | 現在のパスワードが必要。間違いはログインと同じ回数制限（15 分に 5 回）に数える。変更すると本人の全ログインを失効させ、新しいセッションを発行する |
| 表示名の変更 | 本人 | 32 文字まで。制御文字や見えない書式文字（文字の向きを変えるものなど）は使えない |

どの操作も監査ログ（`audit_events`）に残ります（`user.create`・`user.password_change`・`user.profile_update`、権限のない呼び出しは `denied`）。

## 5. シナリオモード（Incus）を有効にする

シナリオは既定で無効です。同梱の 10 本はすべて `ready` で、CI（`scenarios` ジョブ）が実 Incus 上で品質ゲート（§5.2）を通しています。
手順は `scripts/ci/incus-lab-setup.sh` と同じです（CI はこのスクリプトで実行しています。**本番サーバーでは実行しないこと**。Incus を初期化します）。

1. Incus を入れて初期化する（ストレージは btrfs か zfs。ルートディスクの容量上限とスナップショットが効くため）: `apt install -y incus btrfs-progs && incus admin init`
2. 専用プロジェクトを作る: `incus project create linuxgym -c features.images=true -c features.profiles=true -c features.storage.volumes=true`
3. ベースイメージを作る（Docker で digest 固定の ubuntu:24.04 から作り、Incus へ取り込みます。外部のイメージサーバーは使いません）: `sudo make image-incus`（= `images/incus/build-images.sh`。`dojo-ubuntu-2404` と `dojo-ubuntu-2404-nas` ができます）
4. サービスユーザーに Incus の権限を与える: `sudo usermod -aG incus-admin linuxgym`（Docker と同じく root 相当です。ADR-0004）
5. 設定で `LINUXGYM_INCUS_ENABLED=true` にして `sudo systemctl restart linuxgym`
6. `sudo linuxgym-admin doctor` で Incus が `OK` になることを確認する。
7. §5.2 の品質ゲートをこのホストで通す。

### 5.1 NAS シナリオ（特権コンテナ・ADR-0005）

- `sudo ./deploy/install.sh --binary ... --enable-nas` で loop プール（`/dev/loop10..19`、既定 1 GiB のスパースファイル。シナリオの `block_devices.size_mb` は必要な最小サイズで、プールの各デバイスはそれ以上にしてください）、udev 規則、ホストの mdadm 自動組み立て無効（`AUTO -all`）を入れ、`LINUXGYM_ALLOW_PRIVILEGED_SCENARIOS=true` にします。
- NAS インスタンスには、渡したディスク（`/dev/xvdX`）と md デバイス（メジャー番号 9）だけを開ける許可（`raw.lxc`）と、そこからの ext4 マウントだけを許す AppArmor 規則（`raw.apparmor`）が付きます。
- **NAS ラボは同時に 1 つだけ**です。`/dev/md0` などの md 名はコンテナではなくホストのカーネルに属するため、2 つ同時に動かすとお互いのアレイが見えてしまいます。2 人目には「ほかの NAS ラボが実行中」と表示されます。
- 終了・リセット時はインスタンス内でアンマウントと `mdadm --stop` をしてから破棄し、次の利用前に loop デバイスの先頭と末尾を消去します。ホストがまだ掴んでいる loop デバイスは自動で隔離（貸し出さない）されます。

### 5.2 シナリオの品質ゲート

```bash
sudo bash -c 'set -a; . /etc/linuxgym/linuxgym.env; set +a; linuxgym scenarios:test -v'                 # 全シナリオ
sudo bash -c 'set -a; . /etc/linuxgym/linuxgym.env; set +a; linuxgym scenarios:test -filter nas-03 -v'   # 1 本だけ
```
- 学習者と同じアプリの処理で、シナリオごとに **開始（構築＋セットアップ＋スナップショット）→ 未対応で不合格 → 誤答（`wrong.sh`）で不合格 → リセットで不合格 → 模範解答（`solution.sh`）で合格 → 振り返りクイズ（正解番号）→ インスタンス破棄** を確認します。
- 専用の使い捨て DB を使うので、学習者のデータには触れません。NAS シナリオは 1 本ずつ順番に動きます。
- 新しいシナリオを `ready` にするには `wrong.sh`（もっともらしいが不十分な対処）が必須です。

## 6. 更新

### 6.1 アプリの更新
> 教材が新しい道具を使うようになった版では、**先に §6.2 でドリル用イメージを作り直し**、`LINUXGYM_DRILL_IMAGE` を書き換えてからインストーラを実行します。古いイメージのままだと `doctor` が `drill image … is too old` で止まり、サービスのログにも同じ内容が出ます。2026-12-25 の版（クラス分け）で git・curl・openssl・ssh を足したので、それより前のイメージは作り直しが必要です。

```bash
sudo ./deploy/install.sh --binary dist/linuxgym-linux-arm64   # チェックサム不一致なら停止する
sudo systemctl restart linuxgym                               # 動いているサービスは再起動で新しい版に切り替わる
```
- マイグレーションはサービス起動前に自動で適用されます。適用済みファイルの改変や、新しいスキーマを古いバイナリで開くことは起動拒否されます。
- 稼働中の学習セッションは再起動後も残ります（起動時の突合で再接続できる状態に戻ります）。
- 教材は `/opt/linuxgym/contents.prev.<日時>` に前の版が残るので、戻すときはディレクトリを入れ替えて再起動します。
- 戻す場合（ロールバック）: 前のバイナリを `/usr/local/bin/linuxgym` に戻す。スキーマが進んでいたら §7 の手順で更新前のバックアップから復元します。

### 6.2 ドリル用イメージの更新
1. §3-2 と同じ手順で新しいイメージを作り、新しい digest を控える。
2. CI と同じ品質ゲートを本番イメージで通す: `sudo linuxgym-admin contents:test -dir /opt/linuxgym/contents -image <新digest>`（検証用コンテナを `-workers` 個（既定 4）作って全ドリルを並列に回し、終わると削除します。520 問で数分です。実行中にサービスを再起動すると、起動時の突合で検証用コンテナが消されて失敗するので、その場合はやり直してください）
3. 設定の `LINUXGYM_DRILL_IMAGE` を書き換えて `sudo systemctl restart linuxgym`。進行中のセッションは古いイメージのまま終わるまで動きます。
4. 古いイメージは、それを使うコンテナがなくなってから削除する: `docker ps -a --filter label=io.linuxgym.app=linuxgym`

## 7. バックアップと復元

- 毎日 03:30 に `linuxgym backup`（`VACUUM INTO` で一貫したコピー → 整合性検査 → 14 世代保持）と `audit:prune` が動きます。
- 手動: `sudo linuxgym-admin backup`
- 状況確認: `systemctl list-timers linuxgym-backup.timer` と `ls -l /var/backups/linuxgym`
- ホスト外への退避（推奨）: `/var/backups/linuxgym` を別の場所（オブジェクトストレージ等）へ定期コピーする。ホストごと失った場合に備えるため。

### 復元（RTO 目標 30 分）
```bash
sudo systemctl stop linuxgym
sudo -u linuxgym cp /var/lib/linuxgym/linuxgym.db /var/lib/linuxgym/linuxgym.db.broken.$(date +%s) || true
sudo rm -f /var/lib/linuxgym/linuxgym.db-wal /var/lib/linuxgym/linuxgym.db-shm
sudo install -m 0600 -o linuxgym -g linuxgym /var/backups/linuxgym/<ファイル名>.db /var/lib/linuxgym/linuxgym.db
sudo systemctl start linuxgym
sudo linuxgym-admin doctor
```
復元後の起動時の突合で、バックアップ以降に作られたコンテナは所有者なしとして削除されます。

**訓練**: 運用開始後 30 日以内に一度、別ディレクトリに復元して `doctor` が通ることを確認してください（改訂計画 §9 フェーズ 5）。

## 8. NAS シナリオ（特権）を有効にする

**学習専用ホストでのみ**行ってください。特権コンテナの root はホストの root です（ADR-0005）。

1. §5 を完了させる。
2. `sudo ./deploy/install.sh --binary ... --enable-nas` を実行する。次が行われます:
   - `/etc/mdadm/mdadm.conf` に `AUTO -all` を追記し、initramfs を更新（ホストが学習用ディスクの RAID を勝手に組まないようにする）
   - `loop10`〜`loop19` を疎なファイルで確保する `linuxgym-loopdev.service` を有効化
   - udev ルールで loop デバイスを linuxgym グループに渡す
3. 設定で `LINUXGYM_ALLOW_PRIVILEGED_SCENARIOS=true` にして再起動。
4. `sudo linuxgym-admin doctor` で mdadm・loop がすべて `OK` であることを確認する。
5. `cat /proc/mdstat` にホスト側で組まれた配列がないことを確認する。あれば `mdadm --stop /dev/mdX` で止めてから使う。

## 9. 監視

| 見るもの | 方法 | 異常の目安 |
|---|---|---|
| 生存・準備 | `curl 127.0.0.1:8080/healthz`、`/readyz` | `/readyz` が 5 分以上失敗 |
| セッション失敗 | `linuxgym_session_failures_total` | 増え続ける |
| 監査書き込み失敗 | `linuxgym_audit_write_failures_total` | 0 より大きい |
| 総当たり | `linuxgym_login_total{outcome="rate_limited"}` | 急増 |
| 容量不足 | `linuxgym_capacity_rejections_total` | 頻発するなら同時数上限の見直し |
| 隔離中の loop | `linuxgym_loop_quarantined_total` | 0 より大きい（§10.4） |
| バックアップ | `systemctl status linuxgym-backup.service` | 失敗状態 |

### 9.1 性能と長時間運用の計測

`linuxgym bench` で、ドリルとシナリオの起動・採点・リセット・終了の時間、端末の応答、HTTP の応答時間、繰り返し後の goroutine とファイル数を測れます。使い捨ての DB を使うので利用者データには触れませんが、コンテナを実際に起動するので利用者がいない時間に実行します。手順と CI での計測結果は docs/operations/performance.md にあります。

| 見るもの | 方法 | 異常の目安 |
|---|---|---|
| goroutine 数 | `go_goroutines` | 利用がないのに増え続ける |
| 開いているファイル | `process_open_fds` | 利用がないのに増え続ける |
| ヒープ | `go_memstats_heap_alloc_bytes` | 利用がないのに増え続ける |
| コンテナ作成・問題の準備 | `linuxgym_sandbox_create_seconds`・`linuxgym_drill_prepare_seconds` | 平均が 1 秒を超える |

大量のファイルを書く作業（パッケージ更新、イメージの作り直し、大きなコピー）の最中は、ディスクの書き出し待ちでコンテナ作成が数秒遅くなります（CI で 1.2 GB の書き出し待ちに 4〜7 秒）。こうした作業は利用者がいない時間に行い、終わったら `sync` してから使い始めます。

## 10. 障害対応

### 10.1 サービスが起動しない
1. `journalctl -u linuxgym -b --no-pager | tail -50` で原因を見る。設定エラーは項目名つきで出ます。
2. `sudo linuxgym-admin doctor` を実行する。
3. マイグレーションのチェックサム不一致が出た場合、バイナリと DB の組み合わせがおかしい。§6.1 のロールバックか §7 の復元を行う。

### 10.2 学習環境が作れない（`sandbox_failed`・`capacity`）
1. `docker info` が応答するか、ディスクに空きがあるか（`df -h /var/lib/docker`）。
2. `LINUXGYM_DRILL_IMAGE` のイメージが存在するか（`docker image inspect <digest>`）。
3. 同時数の上限に達していないか（`linuxgym_active_sessions`）。

### 10.3 コンテナが残っている（掃除漏れ）
- 回収処理が 1 分ごとに動き、起動時にも突合します。手動で回すなら `sudo linuxgym-admin reap`。
- 一覧: `docker ps -a --filter label=io.linuxgym.app=linuxgym`。DB に対応するセッションがないものは削除して構いません。

### 10.4 loop デバイスが隔離された
- 割当前の検査で、ホスト側の誰かが使っていた（holders がある・別のファイルが割り当たっている）ことを意味します。
- `losetup -l`、`ls /sys/block/loopN/holders`、`cat /proc/mdstat` で原因を調べ、`mdadm --stop` などで解放してから `sudo systemctl restart linuxgym-loopdev linuxgym`。

### 10.5 Docker を再起動した・ホストが OOM になった
- 学習用コンテナは止まります。回収処理が 1 分以内に「コンテナが動いていないセッション」を閉じ、学習者は新しいセットを始められます。
- `linuxgym.service` は Docker の再起動で止まらない設定です（`Wants=`）。Docker が戻るまで `/readyz` は 503 を返します。

### 10.6 不正アクセスが疑われる
1. `sudo tailscale serve reset` で公開を止める。
2. `sudo linuxgym-admin user:passwd <user>` で全ログインを無効化する。
3. DB の `audit_events` を確認する（`sqlite3 -readonly /var/lib/linuxgym/linuxgym.db "select * from audit_events order by id desc limit 100"`）。
4. コンテナを全削除して突合させる: `docker rm -f $(docker ps -aq --filter label=io.linuxgym.app=linuxgym)` のあと `sudo systemctl restart linuxgym`。

## 11. 定期点検（月 1 回）

- `sudo linuxgym-admin doctor`
- `systemd-analyze security linuxgym.service`
- OS と Docker の更新状況、`apt list --upgradable`
- バックアップの世代数とホスト外への退避
- ドリル用イメージのベースの更新（§6.2）
