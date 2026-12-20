# ADR-0003: Docker・Incus は公式 SDK ではなく安定 REST API を最小クライアントで直接使う

- 状態: 採用（2026-12-20）

## 背景
Docker の Go クライアントはモジュール分割後 1.0 未満（v0.x）で、API の互換性保証がない。Incus の Go クライアントは依存が大きい。一方、両者の REST API は長く安定している（Docker Engine API はバージョン付き、Incus は `/1.0`）。

## 決定
- Docker は Engine API v1.44 を unix ソケット経由で直接呼ぶ（`src/infrastructure/dockerapi`）。Engine 25 以降と互換。
- Incus は `/1.0` を unix ソケット経由で直接呼ぶ（`src/infrastructure/incusapi`）。非同期操作は operation の wait で待つ。
- 使う API は作成・起動・exec・スナップショット・削除・一覧・ping に限る。

## 結果
- 依存と攻撃面が小さい。コンテナ定義がコード上で一か所にまとまり、硬化設定をテストで固定できる。
- 自前実装の不具合リスクは、Docker は実 Docker の統合テスト、Incus はプロトコル模擬サーバーの単体テストで抑える。Incus の実機検証は未了（改訂計画 §10）。
