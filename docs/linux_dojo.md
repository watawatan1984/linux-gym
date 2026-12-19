# Linux実践学習プラットフォーム「Linux Dojo」システム仕様書・詳細設計書

- **版数**: 1.0.0
- **作成日**: 2026年12月17日
- **対象環境**: Oracle Cloud Infrastructure (OCI) / Ubuntu 24.04 LTS
- **コア技術**: Laravel Go / Inertia.js + xterm.js / SQLite / Docker / Incus (旧LXD) / Tailscale

## 1. プロジェクト概要・目的

### 1.1 背景と目的

業務におけるLinux（Ubuntu）サーバー運用、エディタ操作（Vim / Nano）、障害調査・復旧、およびNAS構築・保守スキルを実践的に習得するための**自分専用・本番同等環境シミュレータ兼学習サイト**を構築する。

### 1.2 設計方針（コアコンセプト）

1. **本番同等の再現性**: 単なるコマンド文字列判定やブラウザ内エミュレータではなく、`systemd`・`journalctl`・仮想ブロックデバイス（RAID / LVM / Samba）が本物として動作するLinux環境を提供する。
2. **省リソース＆高速リセット**: OCIの単一インスタンス上で軽快に動作し、環境破壊時も1〜3秒以内に初期状態へ復元できるようにする。
3. **シングルバイナリ・モノリス**: **Laravel Go** を採用し、UI配信・認証・学習履歴DB・WebSocket PTY中継・Docker/Incus制御を単一アプリケーションに統合して運用コストを最小化する。
4. **ゼロトラスト・プライベート運用**: 自分専用システムとして **Tailscale** 閉域網内にのみ公開し、外部インターネットからの攻撃リスク（踏み台・マイニング悪用）を根本から遮断する。

## 2. システム全体アーキテクチャ

### 2.1 インフラ・ネットワーク構成図

```mermaid
graph TB
    subgraph Client["クライアント端末 (PC / Tablet)"]
        Browser["PWA Browser<br/>(Inertia UI + xterm.js + 補助キーバー)"]
        TS_Client["Tailscale Client"]
        Browser --> TS_Client
    end

    subgraph Tailnet["Tailscale VPN (閉域メッシュネットワーク / HTTPS)"]
        TS_Client <==>|"WireGuard暗号化通信<br/>(443/tcp: HTTPS & WSS)"| TS_Server
    end

    subgraph OCI["OCI Compute Instance (Ubuntu 24.04 LTS / Ampere A1 ARM64)"]
        TS_Server["Tailscale Daemon<br/>(tailscale0 IPのみバインド)"]

        subgraph AppCompose["Docker Compose (app_net)"]
            Caddy["Caddy 2<br/>(Reverse Proxy / TLS終端)"]
            LaravelGo["Laravel Go App (Single Binary)<br/>- UI / Auth / Inertia<br/>- Content Loader (YAML/MD)<br/>- WebSocket PTY Bridge<br/>- Container Manager & GC"]
            SQLite[("SQLite (WAL)<br/>学習進捗・履歴DB")]

            Caddy -->|"HTTP / WebSocket<br/>(:8000)"| LaravelGo
            LaravelGo --> SQLite
        end

        TS_Server --> Caddy

        subgraph HostSockets["ホストOS デーモン & ストレージ"]
            DockerSock["/var/run/docker.sock"]
            IncusSock["/var/lib/incus/unix.socket"]
            LoopDisks["Loopback Devices (仮想HDD)<br/>/dev/loop10, /dev/loop11, /dev/loop12"]
            ContentsDir["教材リポジトリ (/contents)<br/>YAML / Markdown / setup.sh / verify.sh"]
        end

        LaravelGo -.->|"Docker SDK"| DockerSock
        LaravelGo -.->|"Incus Client SDK"| IncusSock
        LaravelGo -.->|"Read-Only Mount"| ContentsDir

        subgraph SandboxDocker["千本ノック層: Docker (sandbox_net / 外部通信遮断)"]
            D1["Drill Container<br/>(軽量Ubuntu / Vim / Nano / 基本ツール)<br/>起動 0.5秒・使い捨て"]
        end

        subgraph SandboxIncus["本番再現層: Incus システムコンテナ (incusbr0)"]
            I1["Scenario Container<br/>(Ubuntu 24.04 + systemd + journald)<br/>Nginx / SSH / UFW / Cron / Samba / mdadm"]
        end

        DockerSock ==> D1
        IncusSock ==> I1
        LoopDisks ===>|"unix-block パススルー<br/>(NAS / RAID シナリオ時のみ)"| I1
    end
```

### 2.2 技術スタック一覧

| **レイヤー** | **採用技術** | **選定理由・役割** |
|---|---|---|
| **クラウド基盤** | OCI Compute (Ubuntu 24.04 LTS) | Always Free枠（Ampere A1: 最大4 OCPU / 24GB RAM）で十分なリソースを確保可能。 |
| **ネットワーク / 認証網** | Tailscale (MagicDNS + HTTPS Cert) | パブリックIPの80/443/22番ポートを全閉鎖したまま、安全なHTTPS/WSS通信とPWA化を実現。 |
| **リバースプロキシ** | Caddy 2 | Tailscale証明書を用いたTLS終端とWebSocket（`/ws/*`）の透過的なリバースプロキシ。 |
| **アプリケーション** | **Laravel Go** (Go 1.27+) | ルーティング、認証、ORM/マイグレーション、Inertia連携、Docker/Incus SDK制御を単一バイナリで実行。 |
| **フロントエンド** | Inertia.js (React or Vue) + TypeScript + Tailwind CSS + Vite Plus | Laravel Go標準スタック。画面遷移なしの2ペイン学習UIを構築。 |
| **Webターミナル** | `xterm.js` + `addon-fit` + `addon-webgl` | ブラウザ上での高速ターミナル描画、ウィンドウリサイズ追従、PWAショートカット保護。 |
| **データベース** | SQLite (WALモード有効化) | 自分専用のためRDBMSコンテナ不要。単一ファイルでバックアップも容易。 |
| **サンドボックス①** | Docker Engine | 千本ノック・辞書お試し用。高速起動（約0.5秒）・省メモリ・即時破棄。 |
| **サンドボックス②** | Incus (旧LXD) システムコンテナ | 障害調査・NAS構築用。Nested Virtualization非対応のOCI上でも `systemd` やブロックデバイス操作を完全再現。 |

## 3. 機能要件・3モード詳細仕様

### 3.1 共通UI・ターミナル仕様（Vim / Nano対策）

Webブラウザ上でVimやNanoをストレスなく操作するため、以下の仕様を必須とする。

1. **PWA（Progressive Web App）スタンドアロン動作**
    - `manifest.webmanifest` で `"display": "standalone"` を指定。
    - デスクトップアプリとして起動することで、`Ctrl+W`（タブ閉じ）、`Ctrl+N`（新規ウィンドウ）、`Ctrl+R`（リロード）等のブラウザショートカット奪取を最小化する。
2. **ターミナル下部「補助キーバー（Virtual Key Bar）」**
    - どうしてもOS/ブラウザに奪われるキーやモバイル・タブレット操作時の補助として、ターミナル直下にワンクリック送信バーを常設する。
    - 配置ボタン：`[ESC]` `[TAB]` `[Ctrl+C]` `[Ctrl+W]` `[Ctrl+R]` `[Ctrl+O]` `[Ctrl+X]` `[Ctrl+D]` `[↑]` `[↓]` `[←]` `[→]`
3. **2ペイン・ワークスペース構成**
    - **左ペイン（35%）**: 問題文、達成条件チェックリスト、段階的ヒントアコーディオン、採点ログ表示。
    - **右ペイン（65%）**: `xterm.js` ターミナル本体、補助キーバー、上部ツールバー（[採点する] [環境リセット] [辞書ドロワーを開く] [接続状態インジケータ]）。

### 3.2 モード1：千本ノックモード（Daily Drill）

基礎コマンドとエディタ操作を「考えずに指が動くレベル」まで反復する日課モード。

- **出題構成**: 1日50問を目標とし、負荷分散のため **「1セット10問 × 5セット」** で構成する。
- **対象カテゴリ**:
    1. `file_ops`: ファイル・ディレクトリ操作（`ls`, `cp`, `mv`, `rm`, `mkdir`, `find`, `ln`）
    2. `perm_user`: 権限・所有者・ユーザー管理（`chmod`, `chown`, `umask`, `sudo`, `id`）
    3. `text_pipe`: テキスト処理・パイプ・リダイレクト（`grep`, `awk`, `sed`, `cut`, `sort`, `uniq`, `wc`, `xargs`）
    4. `proc_sys`: プロセス・リソース・ネットワーク基礎（`ps`, `kill`, `df`, `du`, `free`, `ss`, `ip`, `tar`）
    5. `vim`: Vim実践編集（行移動、単語削除/変更、矩形選択、検索置換 `:s`、分割操作）
    6. `nano`: Nano実践編集（検索 `^W`、置換 `^\`、行切り取り/貼り付け `^K`/`^U`、保存終了 `^O`/`^X`）
- **間隔反復（Spaced Repetition）出題ロジック**:
    - 各問題の「正解/不正解」「ヒント閲覧有無」「解答所要時間」を記録し、習熟度レベル（Box 1〜5）を更新する。
    - 日次セット生成時、**「復習期限が到来した苦手問題（70%）」＋「未出題・新規問題（30%）」** の比率で自動編成する。
- **実行環境最適化**:
    - 1問ごとにコンテナを再作成するとテンポが悪くなるため、**1セット（10問）中は同一Dockerコンテナを維持**し、問題切り替え時に作業ディレクトリ（`/workspace`）のみクリーンアップ＆初期ファイル再配置を行う（切り替え0.1秒以内）。

### 3.3 モード2：シナリオケースモード（Troubleshooting & NAS Lab）

本番さながらの障害発生環境や未構築環境に入り、原因究明から復旧・構築・恒久対策までを追体験するモード。

- **段階的ヒントシステム**:
    - ヒントを開くと記録が残り、自力解決度のスコアに反映される（ペナルティではなく成長指標として可視化）。
    - **Level 1（観察の指針）**: どのログや状態を見るべきかのヒント。
    - **Level 2（調査コマンド）**: 実行すべき具体的な調査コマンド例。
    - **Level 3（解決アプローチ）**: 原因の解説と修正手順の概要。
- **事後振り返りクイズ（Root Cause Quiz）**:
    - `verify.sh` による環境復旧判定に合格した直後、**「今回の根本原因（または再発防止策）として正しいものはどれか？」** という選択式クイズを出題する。当てずっぽうの復旧を防ぎ、原理原則を定着させる。
- **初期収録シナリオ一覧（拡張可能）**:

| **カテゴリ** | **シナリオID** | **タイトル・学習テーマ** | **使用ランタイム / 特殊デバイス** |
|---|---|---|---|
| **Ubuntu障害** | `ub-01-disk-full` | ディスク使用率100%・削除しても空きが増えない（プロセスが掴んだ巨大ログの解放） | Incus (`systemd`, `lsof`) |
| **Ubuntu障害** | `ub-02-inode-exhaust` | 空き容量はあるのに `No space left on device`（大量小ファイルによるinode枯渇） | Incus (`df -i`, `find`) |
| **Ubuntu障害** | `ub-03-nginx-403` | Webサーバーが403/502を返す（権限ミス・SELinux/AppArmor・ソケット設定調査） | Incus (`systemctl`, `journalctl`) |
| **Ubuntu障害** | `ub-04-port-conflict` | サービスが起動直後に落ちる（ポート競合プロセスの特定と停止・自動起動解除） | Incus (`ss -tulpn`, `systemctl`) |
| **Ubuntu障害** | `ub-05-dns-firewall` | IP直打ちは通るが外部APIに繋がらない（`resolv.conf` / `ufw` ルール不備の切り分け） | Incus (`ufw`, `dig`, `curl`) |
| **NAS構築・保守** | `nas-01-fstab-boot` | `/etc/fstab` 記述ミスによるマウント失敗の復旧と `nofail` / UUID指定による安全化 | Incus + Loopback Disk 1本 |
| **NAS構築・保守** | `nas-02-raid1-build` | `mdadm` によるソフトウェアRAID1構築・ファイルシステム作成・マウント永続化 | Incus + Loopback Disk 2本 |
| **NAS構築・保守** | `nas-03-raid-degrade` | **【実戦】RAIDアレイ片肺故障アラートからの不良ディスク切り離し・新ディスク投入・リビルド** | Incus + Loopback Disk 3本 |
| **NAS構築・保守** | `nas-04-samba-perm` | Samba共有フォルダの構築と「繋がるが書き込めない」Linux権限×Samba設定の二重罠解決 | Incus (`smbd`, `smbpasswd`) |
| **NAS構築・保守** | `nas-05-rsync-timer` | `rsync` と `systemd.timer`（または `cron`）による世代管理バックアップとリストア訓練 | Incus + Loopback Disk 2本 |

### 3.4 モード3：実戦辞書・参考書モード（Field Reference）

`man` の丸写しではなく、現場で使うオプションと事故防止知識に特化したリファレンス。

- **記事構成テンプレート**:
    1. **一言でいうと**: コマンドの役割を1行で要約。
    2. **現場の鉄板パターン BEST 3**: 実務で9割を占める組み合わせ例（コピーボタン付き）。
    3. **事故防止・危険オプション警告**: 本番環境で打つ前に確認すべき注意点（例：`rm -rf`, `chmod -R`, `rsync --delete`, `mdadm --zero-superblock`）。
    4. **関連する千本ノック・シナリオへのリンク**: 読んだ直後に練習問題へ飛べる導線。
- **「今すぐサンドボックスで試す」機能**:
    - 辞書ページ単体で開いている場合もボタン1つで軽量Dockerコンテナを起動し、記載のコマンドをその場で叩いて挙動を確認できる。
    - シナリオ・千本ノック実行中は、画面右端から**スライドドロワー**として辞書を検索・閲覧できる（`Cmd/Ctrl + K` でインクリメンタル検索）。

## 4. コンテンツ（教材）データ設計

教材データはDBにハードコードせず、すべてGit管理可能なファイルベース（`/contents`）で定義する。アプリ起動時（または管理画面の「教材リロード」実行時）にメタデータをSQLiteへ同期する。

### 4.1 コンテンツディレクトリ構造

```text
contents/
├── dictionary/
│   ├── linux/
│   │   ├── find.md
│   │   ├── grep.md
│   │   └── systemctl.md
│   ├── editors/
│   │   ├── vim-navigation.md
│   │   └── nano-basics.md
│   └── nas/
│       ├── mdadm.md
│       └── samba.md
├── drills/
│   ├── file_ops/
│   │   └── 001_find_large_logs.yaml
│   ├── vim/
│   │   └── 001_replace_port.yaml
│   └── nano/
│       └── 001_comment_out.yaml
└── scenarios/
    ├── ub-03-nginx-403/
    │   ├── scenario.yaml
    │   ├── setup.sh
    │   └── verify.sh
    └── nas-03-raid-degrade/
        ├── scenario.yaml
        ├── setup.sh
        └── verify.sh
```

### 4.2 千本ノック定義スキーマ（`contents/drills/vim/001_replace_port.yaml`）

```yaml
id: "drill-vim-001"
category: "vim"
title: "Vimで設定ファイル内のポート番号を一括置換する"
difficulty: 1
estimated_seconds: 45
related_docs:
  - "editors/vim-navigation"
prompt: |
  `/workspace/app.conf` を **vim** で開き、ファイル内に複数箇所存在する
  ポート番号 `8080` をすべて `9090` に置換して保存してください。
  （※他の数値 `18080` などは書き換えないよう注意してください）
setup_script: |
  #!/usr/bin/env bash
  set -euo pipefail
  cat << 'EOF' > /workspace/app.conf
  listen_port = 8080
  admin_port = 18080
  upstream_url = http://127.0.0.1:8080/api
  backup_port = 8080
  EOF
verify_script: |
  #!/usr/bin/env bash
  set -euo pipefail
  EXPECTED=$'listen_port = 9090\nadmin_port = 18080\nupstream_url = http://127.0.0.1:9090/api\nbackup_port = 9090'
  ACTUAL=$(cat /workspace/app.conf)
  if [ "$ACTUAL" = "$EXPECTED" ]; then
    echo "正解！単語境界を意識して正確に9090へ置換されています。"
    exit 0
  else
    echo "不一致です。現在の /workspace/app.conf の内容を確認してください（18080まで置換していませんか？）。"
    exit 1
  fi
hints:
  - "Vimのコマンドラインモードで `:%s/検索文字列/置換文字列/g` を使います。"
  - "`18080` を巻き込まないためには、単語境界 `\\<8080\\>` を使うか、`c` フラグ（`:%s/8080/9090/gc`）で確認しながら置換するのが安全です。"
```

### 4.3 シナリオ定義スキーマ（`contents/scenarios/nas-03-raid-degrade/scenario.yaml`）

```yaml
id: "nas-03-raid-degrade"
category: "nas"
title: "RAID1アレイのディスク片肺故障からの交換・リビルド復旧"
difficulty: 3
runtime:
  type: "incus"
  base_image: "dojo-ubuntu-2404-nas"
  limits:
    cpu: "2"
    memory: "512MiB"
  block_devices:
    count: 3           # /dev/loopX を3本割り当て（コンテナ内では /dev/xvda, xvdb, xvdc として認識）
    size_mb: 200
related_docs:
  - "nas/mdadm"
description: |
  社内NASサーバー（マウント先: `/srv/nas`）からディスク障害アラートが発生しました。
  現在RAID1アレイ（`/dev/md0`）は片肺運転（Degraded）状態ですが、`/srv/nas/important.txt` のデータは辛うじて読めています。

  **【ミッション】**
  1. 故障しているブロックデバイスを特定し、`/dev/md0` アレイから安全に切り離し（remove）てください。
  2. サーバーには既に交換用の未使用予備ディスクが1本接続されています。これを特定して `/dev/md0` に追加し、リビルドを完了させてください。
  3. `/srv/nas/important.txt` のデータが破損せず保持されていることを確認してください。
objectives:
  - "`/dev/md0` が2本のアクティブなディスクで正常稼働（`[UU]`）していること"
  - "故障ディスクがアレイから除外されていること"
  - "`/srv/nas/important.txt` が正常に読み取れること"
hints:
  - level: 1
    text: "まずは `cat /proc/mdstat` または `sudo mdadm --detail /dev/md0` でアレイの状態と故障ディスク（faulty）を確認し、`lsblk` で未使用の予備ディスクを探しましょう。"
  - level: 2
    text: "故障ディスクの切り離しは `sudo mdadm --manage /dev/md0 --remove /dev/xvdX`、予備ディスクの追加は `sudo mdadm --manage /dev/md0 --add /dev/xvdY` です。"
  - level: 3
    text: "`/dev/xvdb` が faulty 状態です。`mdadm /dev/md0 -r /dev/xvdb` で外し、未使用の `/dev/xvdc` を `mdadm /dev/md0 -a /dev/xvdc` で追加後、`cat /proc/mdstat` でリカバリ完了（`[UU]`）を待ってから採点してください。"
review_quiz:
  question: "実務でRAID1の故障ディスクを物理的に引き抜く前に、OS上で必ず確認・実施すべきこととして最も適切なものはどれですか？"
  choices:
    - "アレイ全体を一度 `--stop` してアンマウントしないとディスクを切り離せない"
    - "`mdadm --detail` や `smartctl` で故障ディスクのシリアル番号を控え、正常稼働中のもう1本を誤って抜かないようにする"
    - "予備ディスクを追加する前に `/srv/nas` を `mkfs.ext4` で再フォーマットする必要がある"
  correct_index: 1
  explanation: "現場で最も多い重大事故は「正常に動いている片方のHDDを誤って抜いてRAIDを全損させる」ことです。必ずシリアル番号やエンクロージャLEDで対象ドライブを特定し、`--fail` & `--remove` 後に交換します。"
```

### 4.4 カンニング防止・セキュア採点方式

- `setup.sh` および `verify.sh` は**学習コンテナ内にボリュームマウントしない**。
- **セットアップ時**: Laravel GoがDocker SDK（`CopyToContainer`）またはIncus SDK（`CreateInstanceFile`）で `setup.sh` をメモリ上から送り込んで root 実行し、完了直後にスクリプトファイルを削除した上で `broken` スナップショットを取得する。
- **採点時**: 同様に `verify.sh` を一時ファイル（パーミッション `0700`、root所有）として流し込んで実行し、終了コード（`0` = 合格 / 非`0` = 不合格）と標準出力を回収後、即座に削除する。学習者（一般ユーザー `ubuntu`、`sudo` 可能）が事前に採点スクリプトを読んで答えを知ることはできない。

## 5. データベース設計（SQLite）

Laravel GoのForward-onlyマイグレーションで管理するテーブル構成。SQLite接続時に `PRAGMA journal_mode=WAL;` と `PRAGMA busy_timeout=5000;` を自動適用する。

### 5.1 ER図

```mermaid
erDiagram
    users ||--o{ lab_sessions : "起動する"
    users ||--o{ drill_progresses : "習熟度を保持"
    users ||--o{ attempt_logs : "試行履歴を記録"
    users ||--o{ scenario_completions : "クリア状況を保持"
    users ||--o{ daily_stats : "日次集計を持つ"

    users {
        integer id PK
        string name
        string email UK
        string password
        integer daily_goal_count "デフォルト50"
        datetime created_at
        datetime updated_at
    }

    content_items {
        string id PK "例: drill-vim-001 / nas-03-raid-degrade"
        string mode "drill | scenario | dictionary"
        string category "file_ops | vim | nano | ubuntu | nas"
        string title
        integer difficulty "1..5"
        string file_path "YAML/MDの相対パス"
        string content_hash "変更検知用SHA256"
        datetime synced_at
    }

    lab_sessions {
        string id PK "UUID"
        integer user_id FK
        string mode "drill | scenario | sandbox"
        string current_content_id FK
        string runtime_type "docker | incus"
        string container_name "実コンテナ名"
        string allocated_loops_json "割当済 /dev/loop番号配列"
        string status "provisioning | running | resetting | terminated"
        datetime last_active_at "GC判定用タイムスタンプ"
        datetime created_at
    }

    drill_progresses {
        integer id PK
        integer user_id FK
        string content_id FK
        integer box_level "間隔反復レベル 1..5"
        integer pass_count
        integer fail_count
        integer best_time_sec
        datetime next_review_at "次回優先出題日時"
        datetime last_attempted_at
    }

    scenario_completions {
        integer id PK
        integer user_id FK
        string content_id FK
        string status "in_progress | verified | completed"
        integer max_hint_level_used "0..3"
        boolean quiz_passed
        integer best_clear_sec
        integer clear_count
        datetime first_cleared_at
        datetime last_cleared_at
    }

    attempt_logs {
        integer id PK
        integer user_id FK
        string session_id FK
        string content_id FK
        string mode "drill | scenario"
        boolean passed
        integer elapsed_sec
        integer hint_level_used
        text verify_output "verify.shの標準出力"
        datetime created_at
    }

    daily_stats {
        integer id PK
        integer user_id FK
        date target_date "YYYY-MM-DD"
        integer drills_solved_count
        integer scenarios_cleared_count
        integer active_study_sec
    }
```

### 5.2 間隔反復（`drill_progresses.box_level`）更新ルール

- **ヒントなしで制限時間内に一発合格**: `box_level` を `+1`（上限5）。
    - 次回復習間隔: Box 1 = 当日/翌日、Box 2 = 2日後、Box 3 = 5日後、Box 4 = 14日後、Box 5 = 30日後。
- **ヒント閲覧ありで合格**: `box_level` 据え置き（次回は2日後）。
- **採点不合格またはスキップ**: `box_level` を `1` にリセット（翌日必ず再出題）。

## 6. アプリケーション詳細設計（Laravel Go）

### 6.1 ディレクトリ構成

```text
linux-dojo/
├── cmd/
│   └── app/
│       └── main.go                 # Laravel Go エントリポイント
├── config/                         # アプリ設定 (DB, Auth, Sandbox上限設定等)
├── routes/
│   └── web.go                      # Inertia画面ルート・操作API・WebSocketルート定義
├── handlers/
│   ├── dashboard_handler.go        # ホーム（今日のノック進捗・ヒートマップ・再開導線）
│   ├── drill_handler.go            # 千本ノックセット生成・問題切替・採点
│   ├── scenario_handler.go         # シナリオ一覧・起動・ヒント開示・採点・クイズ判定
│   ├── dictionary_handler.go       # 辞書閲覧・全文/タグ検索・お試しコンテナ起動
│   └── terminal_ws_handler.go      # WebSocket ⇔ Docker/Incus PTY 双方向ストリーム中継
├── internal/
│   ├── content/
│   │   ├── loader.go               # /contents 配下のYAML/Markdownパーサ・DB同期
│   │   └── schema.go               # Drill / Scenario / Dictionary 構造体定義
│   ├── sandbox/
│   │   ├── manager.go              # Runtime共通インターフェース (Start/Exec/PTY/Reset/Destroy)
│   │   ├── docker_driver.go        # Docker SDK実装 (千本ノック・辞書サンドボックス用)
│   │   ├── incus_driver.go         # Incus Client SDK実装 (障害調査・NAS用)
│   │   └── loopdev_pool.go         # NAS用仮想ブロックデバイス (/dev/loop10..19) 排他プール管理
│   └── srs/
│       └── scheduler.go            # 間隔反復アルゴリズムによる日次50問ピックアップ
├── commands/
│   ├── schedule.go                 # 定期バッチ (アイドル30分超のコンテナ&loopデバイス自動回収)
│   └── sync_contents.go            # CLIコマンド: `./app contents:sync`
├── database/
│   └── migrations/
│       ├── migrations.go           # Forward-only マイグレーション登録スライス
│       └── 2026_12_17_000001_init_dojo_tables.go
├── resources/
│   ├── js/
│   │   ├── Pages/
│   │   │   ├── Dashboard.tsx
│   │   │   ├── Drill/Play.tsx
│   │   │   ├── Scenario/Index.tsx
│   │   │   ├── Scenario/Play.tsx
│   │   │   └── Dictionary/Show.tsx
│   │   └── Components/
│   │       ├── TerminalPane.tsx    # xterm.js + WebSocket自動再接続 + FitAddon
│   │       ├── VirtualKeyBar.tsx   # Vim/Nano用ショートカット補助バー
│   │       └── DictionaryDrawer.tsx# 画面横スライド辞書
│   └── public/
│       └── manifest.webmanifest    # PWA定義 (standalone表示)
├── contents/                       # 教材データ一式
├── images/                         # 学習コンテナ用ベースイメージ構築スクリプト
│   ├── Dockerfile.drill            # 千本ノック用ベースイメージ
│   └── build_incus_base.sh         # Incus用ベースイメージ作成スクリプト
├── proxy/
│   └── Caddyfile
├── Dockerfile                      # Laravel Go マルチステージビルド (Go 1.27+ / Node)
└── compose.yaml
```

### 6.2 主要ルーティング・API一覧

| **メソッド** | **パス** | **種別** | **役割** |
|---|---|---|---|
| `GET` | `/` | Inertia | ダッシュボード（本日の千本ノック達成率 `N/50`、苦手カテゴリ、進行中シナリオ） |
| `POST` | `/drills/sets/start` | Action | 本日の1セット（10問）を編成し、Dockerコンテナを起動してプレイ画面へ遷移 |
| `POST` | `/drills/sessions/{id}/verify` | JSON | 現在のノック問題を採点（合格時は次問の `setup_script` を即実行して次の問題を返却） |
| `POST` | `/drills/sessions/{id}/reset` | JSON | 現在の問題の `/workspace` を初期状態へ再初期化 |
| `GET` | `/scenarios` | Inertia | シナリオ一覧（Ubuntu障害 / NAS構築、クリア状況・難易度フィルタ） |
| `POST` | `/scenarios/{contentId}/start` | Action | Incusベースからコンテナ複製＋仮想ディスク割当＋`setup.sh` 実行＋スナップショット作成 |
| `POST` | `/scenarios/sessions/{id}/hint` | JSON | 指定レベルのヒントを開示し、`max_hint_level_used` を更新 |
| `POST` | `/scenarios/sessions/{id}/verify` | JSON | `verify.sh` を流し込み実行。合格時は振り返りクイズを表示可能にする |
| `POST` | `/scenarios/sessions/{id}/quiz` | JSON | 振り返りクイズの回答判定・解説返却・シナリオ完全クリア記録 |
| `POST` | `/scenarios/sessions/{id}/reset` | JSON | Incusの `broken` スナップショットへロールバック（約1秒） |
| `DELETE` | `/sessions/{id}` | JSON | セッション明示終了（コンテナ破棄・仮想ディスク返却） |
| `GET` | `/dictionary` / `/dictionary/{slug}` | Inertia / JSON | 辞書一覧・記事詳細（ドロワー呼び出し時はJSONでMarkdown本文を返却） |
| `GET` | `/ws/terminal/{sessionId}` | **WebSocket** | セッションCookie認証後、`xterm.js` と対象コンテナPTYを双方向接続 |

### 6.3 WebSocket ⇔ PTY 通信プロトコル仕様

`xterm.js` と Laravel Go の `terminal_ws_handler.go` 間の通信プロトコル。制御メッセージと標準入出力を明確に分離しつつ低遅延を維持する。

- **クライアント → サーバー（JSONテキストフレーム）**:

    ```jsonc
    // キー入力（通常文字・制御文字 \x1b, \x17 等すべて含む）
    { "type": "input", "data": "vim /etc/nginx/nginx.conf\r" }

    // ターミナル画面サイズ変更（初回接続直後およびウィンドウリサイズ時）
    { "type": "resize", "cols": 132, "rows": 38 }

    // キープアライブ（30秒間隔）
    { "type": "ping" }
    ```

- **サーバー → クライアント**:
    - **バイナリフレーム**: コンテナPTYからの生の標準出力・ANSIエスケープシーケンスバイト列（JSONエンコードのオーバーヘッドとUTF-8分割境界バグを避けるため、`xterm.write( new Uint8Array(event.data) )` で直接描画する）。
    - **テキストフレーム（システム通知のみ）**:

        ```json
        { "type": "status", "state": "resetting", "message": "環境を初期状態に復元しています..." }
        ```

### 6.4 シナリオ起動〜学習〜採点〜リセットのシーケンス図

```mermaid
sequenceDiagram
    autonumber
    actor User as 学習者 (PWA Browser)
    participant App as Laravel Go App
    participant Pool as Loopback Pool (Host)
    participant Incus as Incus Daemon
    participant DB as SQLite

    User->>App: POST /scenarios/nas-03-raid-degrade/start
    App->>DB: 既存アクティブセッション確認・上限チェック
    App->>Pool: 仮想ディスク3本確保 (/dev/loop10..12 をゼロクリア初期化)
    Pool-->>App: 割当完了 [loop10, loop11, loop12]
    App->>Incus: ベースイメージ "dojo-ubuntu-2404-nas" から<br/>コンテナ "lab-xxxx" を高速コピー作成
    App->>Incus: loop10..12 を unix-block (xvda, xvdb, xvdc) としてアタッチ & 起動
    App->>Incus: setup.sh を一時転送・実行 (RAID1構築→片肺faulty状態を再現) → スクリプト削除
    App->>Incus: スナップショット "broken-init" を作成
    App->>DB: lab_sessions レコード保存 (status=running)
    App-->>User: Inertia遷移 (/scenarios/play/{sessionId})

    User->>App: WSS接続 /ws/terminal/{sessionId} (Session Cookie同梱)
    App->>DB: セッション所有者検証
    App->>Incus: Exec "/bin/bash -l" (PTY有効, user=ubuntu, TERM=xterm-256color)
    Incus-->>App: stdin / stdout / resize チャネル確立
    loop リアルタイム演習 (Vim / mdadm / systemctl 等)
        User->>App: WS Text {"type":"input", "data":"..."}
        App->>Incus: PTY stdin 書き込み + last_active_at 更新
        Incus-->>App: PTY stdout バイト列
        App-->>User: WS Binary (ANSIシーケンス直接描画)
    end

    opt 操作ミスで壊しすぎた場合（高速リセット）
        User->>App: POST /scenarios/sessions/{id}/reset
        App->>Pool: loop10..12 の状態はスナップショット時点と整合するよう再初期化または再setup
        App->>Incus: スナップショット "broken-init" へリストア (または再setup)
        App-->>User: 1〜3秒で障害発生直後の状態へ復帰・PTY再接続
    end

    User->>App: POST /scenarios/sessions/{id}/verify ("採点する"ボタン)
    App->>Incus: verify.sh を /root/.verify_run に一時転送・実行 → 即削除
    Incus-->>App: ExitCode=0, Output="OK: RAID1 [UU] 正常稼働を確認しました"
    App->>DB: attempt_logs & scenario_completions (status=verified) 保存
    App-->>User: 合格通知 + 振り返り3択クイズモーダル表示

    User->>App: POST /scenarios/sessions/{id}/quiz (回答送信)
    App->>DB: scenario_completions (status=completed, quiz_passed=true) 更新
    App->>Incus: コンテナ "lab-xxxx" 停止・削除
    App->>Pool: loop10..12 を解放してプールへ返却
    App-->>User: クリア解説表示 & ダッシュボードへ
```

## 7. インフラ・サンドボックス詳細設計（OCI / Ubuntu 24.04）

### 7.1 OCI リソース配分設計

OCI Always Free の **VM.Standard.A1.Flex（ARM64: 2〜4 OCPU / 12〜24GB RAM / 50〜100GB Boot Volume）** を想定したリソース見積もり。

| **コンポーネント** | **常時メモリ消費目安** | **最大同時起動数** | **リソース制限設定** |
|---|---|---|---|
| ホストOS + Tailscale + Docker + Incus | 約 500 MB | 常駐 | - |
| Caddy + Laravel Go + SQLite | **約 60〜100 MB** | 常駐 | Goシングルバイナリのため極めて軽量 |
| 千本ノック用 Dockerコンテナ | 約 20〜40 MB | 1台 | `--memory=256m --cpus=1.0 --pids-limit=128 --network=none` |
| シナリオ用 Incusコンテナ | 約 100〜250 MB | 1台 | `limits.memory=512MiB`, `limits.cpu=2`, `limits.processes=256` |
| NAS仮想ディスクプール | ディスク最大 2 GB | 10本プール | 200MB × 10本のSparseファイル（実使用分のみ消費） |

**ポイント**: 合計でも常時 **1GB未満** のメモリで余裕をもって稼働する。仮に最小構成（1〜2GB RAMのインスタンス）であってもスワップ2GBを設定すれば運用可能。

### 7.2 NAS・RAID再現用「Loopback仮想ディスクプール」の仕組み

OCIのVM上では物理ディスクの動的アタッチを繰り返すとAPI制限やコスト・速度の問題が生じるため、ホストOS上に**仮想HDDプールを管理するsystemdサービス**を用意する。

1. **ホスト起動時のプール作成（`/usr/local/sbin/init-dojo-disks.sh`）**:
    - `/var/lib/linux-dojo/disks/disk{0..9}.img` に `truncate -s 200M` でスパースファイルを10本作成。
    - `losetup /dev/loop10 /var/lib/linux-dojo/disks/disk0.img` 〜 `/dev/loop19` として固定番号でバインド。
2. **シナリオ開始時のクリーン割当**:
    - Laravel Goの `loopdev_pool.go` が未使用の `loop` 番号をロック。
    - 前回のRAIDメタデータやパーティションテーブルが残らないよう、`wipefs -a /dev/loop10` および先頭・末尾の数MBをゼロ埋めして真っ新な未フォーマットHDD状態に戻す。
    - Incus APIでコンテナへブロックデバイスとしてパススルーする：

        ```bash
        # Go SDK内部で行われる操作と同等のコマンド表現
        incus config device add lab-xxxx disk0 unix-block source=/dev/loop10 path=/dev/xvda
        incus config device add lab-xxxx disk1 unix-block source=/dev/loop11 path=/dev/xvdb
        incus config device add lab-xxxx disk2 unix-block source=/dev/loop12 path=/dev/xvdc
        ```

    - これにより、コンテナ内からは **`/dev/xvda`, `/dev/xvdb`, `/dev/xvdc` という3本の本物のディスク**として見え、`fdisk` / `parted` / `mkfs.ext4` / `mdadm` / `mount` / `/etc/fstab` が実機と100%同じ挙動で動作する。

### 7.3 セキュリティ・暴走防止設計（自分専用＋フェイルセーフ）

1. **OCI セキュリティリスト（ファイアウォール）**:
    - イングレス（受信）ルールから `0.0.0.0/0` 宛の **80番・443番・22番ポートをすべて閉鎖**（TailscaleのUDPホールパンチングによるアウトバウンド通信のみで接続成立。初期構築完了後に22番もTailscale SSHへ移行可能）。
2. **フォークボム・無限ループ耐性**:
    - 練習中に誤って無限ループスクリプトやフォークボムを実行してもホストやLaravel Goが巻き添えにならないよう、Dockerには `--pids-limit=128`、Incusには `limits.processes=256` とメモリ上限を強制付与する。
3. **自動ガベージコレクション（放置回収）**:
    - 新しいセッションを開始する際、既存の実行中セッションがあれば自動的に破棄（常にアクティブコンテナは最大1〜2台に維持）。
    - さらに Laravel Go のスケジューラ（`commands/schedule.go`）が5分おきに `last_active_at` をチェックし、**30分以上無操作のコンテナと `loop` デバイスを強制クリーンアップ**する。

## 8. デプロイ用構成ファイル設計

### 8.1 `compose.yaml`

```yaml
services:
  proxy:
    image: caddy:2-alpine
    restart: unless-stopped
    ports:
      # TailscaleインターフェースのIPにのみバインド
      - "${TAILSCALE_IP}:80:80"
      - "${TAILSCALE_IP}:443:443"
    environment:
      APP_DOMAIN: "${APP_DOMAIN}"
    volumes:
      - ./proxy/Caddyfile:/etc/caddy/Caddyfile:ro
      - /var/lib/tailscale/certs:/certs:ro
      - caddy_data:/data
      - caddy_config:/config
    networks:
      - app_net
    depends_on:
      - app

  app:
    build:
      context: .
      dockerfile: Dockerfile
    restart: unless-stopped
    environment:
      APP_ENV: production
      APP_KEY: "${APP_KEY}"
      APP_URL: "https://${APP_DOMAIN}"
      DB_CONNECTION: sqlite
      DB_DATABASE: /data/database.sqlite
      CONTENTS_DIR: /contents
      DOCKER_HOST: "unix:///var/run/docker.sock"
      INCUS_SOCKET: "/var/lib/incus/unix.socket"
      LOOP_POOL_START: "10"
      LOOP_POOL_END: "19"
      SESSION_IDLE_TIMEOUT: "30m"
    volumes:
      - app_data:/data
      - ./contents:/contents:ro
      - /var/run/docker.sock:/var/run/docker.sock
      - /var/lib/incus/unix.socket:/var/lib/incus/unix.socket
      # loopデバイスのwipefs初期化用にホストの該当loopのみ渡す（特権コンテナ回避）
      - /dev/loop10:/dev/loop10
      - /dev/loop11:/dev/loop11
      - /dev/loop12:/dev/loop12
      - /dev/loop13:/dev/loop13
      - /dev/loop14:/dev/loop14
    networks:
      - app_net

networks:
  app_net:
    driver: bridge

volumes:
  caddy_data:
  caddy_config:
  app_data:
```

### 8.2 `proxy/Caddyfile`

```caddyfile
{$APP_DOMAIN} {
    tls /certs/{$APP_DOMAIN}.crt /certs/{$APP_DOMAIN}.key

    encode zstd gzip

    # Laravel Go 単一コンテナへHTTP・WebSocketすべてプロキシ
    reverse_proxy app:8000
}
```

## 9. 段階的実装マイルストーン（MVP → 完成）

サイト構築そのものをLinux学習のステップとして楽しみながら、最短で日課運用に入るための4フェーズ計画。

### Phase 1：OCI基盤構築 ＆ Webターミナル疎通（目安：週末1〜2日）

- OCI上にUbuntu 24.04インスタンスを作成し、Tailscaleを導入（MagicDNS＋HTTPS証明書取得、OCI側のパブリック受信ポート閉鎖）。
- Docker Engine と Incus をインストールし、初期ネットワーク・ストレージプールを初期化。
- `laravel new linux-dojo --go` でプロジェクト作成、認証機能とSQLite（WAL）をセットアップ。
- `xterm.js` ＋ `VirtualKeyBar` ＋ WebSocket PTY中継ハンドラを実装し、ブラウザ（PWA）からDockerコンテナ内の `bash` / `vim` / `nano` が画面リサイズ込みで快適に動くことを確認。

### Phase 2：千本ノックモード ＆ 辞書モード稼働（目安：1週間）

- `/contents` ローダー（YAML / Markdown → SQLiteメタデータ同期）を実装。
- 千本ノックの出題・`verify_script` 採点・間隔反復（Box 1〜5）ロジック・日次50問カウンターを実装。
- 辞書モード（Markdown表示・`Ctrl+K` スライドドロワー検索）を実装。
- 初期ドリル30問（基本コマンド20問＋Vim 5問＋Nano 5問）を作成し、**毎日の日課運用を開始**。

### Phase 3：Incus連携 ＆ Ubuntu障害調査シナリオ実装（目安：1〜2週間）

- `incus_driver.go`（ベースコンテナ複製、`setup.sh` 注入、`broken-init` スナップショット作成・1秒ロールバック、自動GC）を実装。
- 段階的ヒントUIと事後振り返り3択クイズ機能を実装。
- Ubuntu障害シナリオ5本（ディスク100%、inode枯渇、Nginx権限エラー、ポート競合、DNS/UFW障害）を作成。

### Phase 4：仮想ディスクプール ＆ NAS構築・保守シナリオ実装（目安：1週間）

- ホスト側のLoopback仮想ディスク初期化サービスと `loopdev_pool.go` を実装。
- NAS構築・保守シナリオ5本（`/etc/fstab` 復旧、RAID1構築、RAID片肺故障リビルド、Samba権限トラブル、`rsync` 定期バックアップ）を作成。
- ダッシュボードの苦手コマンド分析・連続学習ストリーク表示を整えてv1.0完成。
