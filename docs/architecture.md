# アーキテクチャ

Linux Gym（Linux Dojo）は、Go の単一バイナリ（JSON API・WebSocket ターミナル・埋め込み SPA）と、学習環境を作る Docker / Incus からなります。全体方針と変更理由は [改訂計画](plan/enterprise-plan.md)、判断の記録は [`docs/adr/`](adr/) を参照してください。

## 1. 全体構成

```mermaid
graph TB
  subgraph Browser["ブラウザ / PWA"]
    SPA["React SPA（web/）\nxterm.js・補助キーバー・辞書ドロワー"]
  end
  subgraph Host["ホスト（Ubuntu 24.04）"]
    TS["tailscale serve\n(HTTPS 終端)"]
    subgraph Bin["linuxgym（systemd・専用ユーザー）"]
      IF["interface/httpapi\nルーティング・認証・CSRF・WS"]
      AP["application/app\nユースケース・回収・突合"]
      DM["domain\n教材・SRS・状態機械・サンドボックス境界"]
      IN["infrastructure\nsqlite・dockerapi・incusapi・loopdev・metrics・config・contentfs"]
    end
    DB[("SQLite (WAL)")]
    DK["dockerd"]
    IC["incusd（任意）"]
  end
  SPA <-->|"HTTPS / WSS"| TS --> IF
  IF --> AP --> DM
  AP -->|"ports"| IN
  IN --> DB
  IN -->|"Engine API v1.44"| DK
  IN -->|"REST /1.0"| IC
```

## 2. レイヤーと依存ルール

| レイヤー | 場所 | 責務 | 依存してよいもの |
|---|---|---|---|
| ドメイン | `src/domain/{content,srs,session,sandbox}` | 教材の妥当性、間隔反復、セッション状態機械、サンドボックスの抽象 | 標準ライブラリのみ |
| アプリケーション | `src/application/{app,labops,contenttest,ports}` | ログイン、ドリル・シナリオの進行、採点の実行、回収、突合、監査 | ドメイン、`ports` |
| インフラ | `src/infrastructure/*` | SQLite、Docker/Incus クライアント、loop プール、設定、メトリクス、教材の読み込み | ドメイン、`ports` |
| インターフェース | `src/interface/httpapi`、`cmd/linuxgym` | HTTP・WebSocket・CLI | すべて |

- 依存は内側に向かうだけ。ドメインは何にも依存しません。
- DB への永続化はアプリケーション層の `ports.Store` インターフェース越しに行い、`src/infrastructure/sqlite` が実装します。

## 3. 主な流れ

### ドリルのセット

```mermaid
sequenceDiagram
  participant U as ブラウザ
  participant A as app.Service
  participant R as dockerapi.Runtime
  participant D as SQLite
  U->>A: POST /api/drills/sets
  A->>D: 前のセッションを replaced で終了、新セッション provisioning
  A->>R: Create（硬化済みコンテナ）
  A->>R: 1 問目の setup（stdin 経由）
  A->>D: running、セット内容を保存
  U->>A: WS /ws/terminal/{id}（学習者として bash）
  U->>A: POST verify
  A->>R: verify（stdin 経由・タイムアウト付き）
  A->>D: 採点記録・SRS 更新・日次集計・監査
  A->>R: 掃除 → 次の問題の setup
```

### 回収と突合
- **回収（毎分）**: 無操作・寿命超過・破棄失敗のセッションを終了。期限切れのログインを掃除。
- **突合（起動時）**: DB とコンテナ実体を照合し、孤児コンテナを削除、実体のないセッションを閉じ、loop 割当を戻す。

## 4. ディレクトリ

```
cmd/linuxgym/        CLI（serve・migrate・contents:*・user:*・backup・reap・doctor など）
src/domain/          ドメイン
src/application/     ユースケース
src/infrastructure/  外部とのやり取り
src/interface/       HTTP・WebSocket
web/                 React SPA（ビルド成果物は web/static/app に出力してバイナリに埋め込む）
contents/            教材（drills・reflex・scenarios・dictionary）
images/              学習環境のイメージ（drill: Dockerfile、incus: ベースイメージ作成スクリプト）
deploy/              systemd・インストーラ・udev・Caddy 例・設定例
tests/               unit / integration（実 Docker）/ e2e（実 HTTP+WS+Docker）
specs/feature-specs/ 機能仕様（受入基準とテストの対応）
docs/                計画・ADR・脅威モデル・運用・API・ドメインモデル
docker/, .devcontainer/  開発環境
```

## 5. 関連文書

- [API 仕様](api-spec.md) / [ドメインモデル](domain-model.md)
- [脅威モデル](security/threat-model.md) / [運用手順書](operations/runbook.md)
- 原計画（プロダクトの意図）: [linux_dojo.md](linux_dojo.md)
