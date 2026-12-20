# ADR-0002: 画面は React SPA + JSON API とし、Go バイナリに埋め込む

- 状態: 採用（2026-12-20）
- 関連: ADR-0001

## 背景
原計画の Inertia.js は Laravel Go のサーバー側アダプタが前提。ADR-0001 で Laravel Go を採らないため、同じ体験を別の方法で実現する必要がある。

## 決定
- React 19 + TypeScript（strict）+ Vite で SPA を作り、`web/static/app` に出力して `go:embed` でバイナリに含める。
- サーバーとは JSON API（`/api/*`）と WebSocket（`/ws/terminal/{id}`）で通信する。仕様は `docs/api-spec.md`。
- 依存はすべて完全一致で固定し、`package-lock.json` をコミット、CI は `npm ci` と `npm audit` を実行する。
- `dangerouslySetInnerHTML` は使わない（教材の Markdown は自前の安全なレンダラで表示）。

## 結果
- 原計画の画面仕様（2 ペイン、補助キーバー、辞書ドロワー、PWA）はそのまま実現できる。
- フロントの成果物がない状態でもバイナリはビルドでき、その場合は案内ページを返す。
