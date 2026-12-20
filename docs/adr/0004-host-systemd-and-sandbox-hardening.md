# ADR-0004: アプリはホスト上の systemd サービスとして動かし、学習環境は多層で硬化する

- 状態: 採用（2026-12-20）

## 背景
アプリは学習者ごとのコンテナを作るため、Docker と Incus のソケットにアクセスする必要がある。ソケットにアクセスできる主体は実質 root 相当になる。これはアプリをコンテナに入れて docker.sock をマウントしても同じで、隔離にはならない。

## 決定
1. アプリは専用ユーザー `linuxgym` の systemd サービスとして動かし、`ProtectSystem=strict`、`NoNewPrivileges`、`SystemCallFilter=@system-service`、書き込み先の限定、デバイスは loop のみ許可などで絞る。
2. ソケット権限が root 相当であることは脅威モデルに明記し、以下で補う: tailnet 限定公開、アプリ内認証、コンテナ定義を固定してリクエストから変更不可にする、監査ログ。
3. ドリル用コンテナは次の設定で作る（`dockerapi.Runtime.BuildConfig` が唯一の定義元で、単体テストが固定する）:
   - ネットワークなし、CapDrop ALL（sudo・chown・chmod に必要な最小の能力だけ追加）、ルート読み取り専用
   - 書ける場所は容量上限つき tmpfs（`/workspace`・`/home/ubuntu` は実行可、`/tmp`・`/var/tmp`・`/root`・`/run` は noexec）
   - メモリ（スワップ込み）・CPU・プロセス数・ファイル数・ファイルサイズの上限、ログドライバ none、OOM 優先度を高く
   - 特権・デバイス追加は拒否
4. 採点スクリプトは ADR-0006 の方法で実行する。

## 結果
- コンテナの外に出るにはカーネルの脆弱性が必要になる。追加の防御として Docker の userns-remap を runbook で推奨し、`linuxgym doctor` が未設定を警告する。
