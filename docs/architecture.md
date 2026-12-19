# アーキテクチャ概要

このプロジェクトのアーキテクチャを、ドキュメントアズコード（Documentation as Code）として定義します。
Mermaid 図を使用し、人間・AI 両方が読みやすい構成にしています。

## 全体構成

```mermaid
graph TD
    subgraph Client [クライアント層]
        UI[Web UI / SPA]
        API[API クライアント / モバイル]
        CLI[CLI ツール]
    end

    subgraph Interface [インターフェース層 (src/interface)]
        Controller[コントローラ / ハンドラ]
        Presenter[プレゼンター]
        Gateway[外部APIゲートウェイ]
    end

    subgraph Application [アプリケーション層 (src/application)]
        UseCase[ユースケース]
        Service[アプリケーションサービス]
        DTO[DTO / コマンドオブジェクト]
    end

    subgraph Domain [ドメイン層 (src/domain)]
        Entity[エンティティ]
        ValueObject[値オブジェクト]
        RepositoryInterface[リポジトリインターフェース]
        DomainService[ドメインサービス]
        Event[ドメインイベント]
    end

    subgraph Infrastructure [インフラストラクチャ層 (src/infrastructure)]
        RepositoryImpl[リポジトリ実装]
        DB[(データベース)]
        Cache[(キャッシュ / Redis)]
        MQ[メッセージキュー]
        ExternalAPI[外部API連携]
    end

    subgraph External [外部システム]
        Redmine[Redmine]
        Slack[Slack]
        Mail[メールサーバー]
    end

    UI --> Controller
    API --> Controller
    CLI --> Controller

    Controller --> UseCase
    Presenter --> UseCase
    Gateway --> UseCase

    UseCase --> Entity
    UseCase --> ValueObject
    UseCase --> RepositoryInterface
    UseCase --> DomainService

    RepositoryInterface -.-> RepositoryImpl
    RepositoryImpl --> DB
    RepositoryImpl --> Cache
    Gateway --> ExternalAPI

    UseCase --> Redmine
    UseCase --> Slack
    UseCase --> Mail

    classDef client fill:#e1f5fe,stroke:#01579b
    classDef interface fill:#fff3e0,stroke:#e65100
    classDef application fill:#f3e5f5,stroke:#4a148c
    classDef domain fill:#e8f5e9,stroke:#1b5e20
    classDef infrastructure fill:#fce4ec,stroke:#880e4f
    classDef external fill:#eceff1,stroke:#37474f

    class UI,API,CLI client
    class Controller,Presenter,Gateway interface
    class UseCase,Service,DTO application
    class Entity,ValueObject,RepositoryInterface,DomainService,Event domain
    class RepositoryImpl,DB,Cache,MQ,ExternalAPI infrastructure
    class Redmine,Slack,Mail external
```

## レイヤー別責務

| レイヤー | 置く場所 | 責務 | 依存方向 |
|----------|---------|------|---------|
| インターフェース層 | `src/interface/` | HTTP リクエストの受理、レスポンスの生成、認証・認可 | 内側へ依存 |
| アプリケーション層 | `src/application/` | ユースケースの orchestration、トランザクション管理、ドメインサービス呼び出し | 内側へ依存 |
| ドメイン層 | `src/domain/` | ビジネスルール、エンティティ、値オブジェクト、リポジトリインターフェース | 依存なし（最も内側） |
| インフラストラクチャ層 | `src/infrastructure/` | DB アクセス、外部 API、キャッシュ、メッセージング | 外側へ依存 |

## 依存関係ルール（DDD クリーンアーキテクチャ）

1. **外側のレイヤーは内側のレイヤーにのみ依存する**
2. **ドメイン層は他のどのレイヤーにも依存しない**
3. **インターフェースはドメイン層に定義され、インフラストラクチャ層で実装される**

## ディレクトリ構造（アーキテクチャ対応）

```
project-root/
├── src/
│   ├── domain/          # ドメイン層：エンティティ、値オブジェクト、リポジトリIF
│   ├── application/     # アプリケーション層：ユースケース、アプリケーションサービス
│   ├── infrastructure/  # インフラ層：DBリポジトリ実装、外部APIクライアント
│   └── interface/       # インターフェース層：コントローラ、ハンドラ、ルーティング
├── tests/
│   ├── unit/            # ユニットテスト（ドメイン層中心）
│   ├── integration/     # 統合テスト（DB・外部API連携）
│   └── e2e/             # E2Eテスト（画面・API エンドツーエンド）
├── specs/
│   └── feature-specs/   # 機能仕様（Spec駆動開発）
├── docs/
│   ├── architecture.md  # 本ファイル
│   ├── domain-model.md  # ドメインモデル
│   ├── api-spec.md      # API仕様
│   ├── onboarding.md    # オンボードチェックリスト
│   ├── redmine-setup.md # Redmineセットアップ手順
│   └── adr/             # アーキテクチャ決定記録
├── docker/
│   └── compose.yml      # 開発環境 Docker Compose
├── .devcontainer/
│   └── devcontainer.json # VS Code Dev Container
├── scripts/
│   ├── bootstrap.sh     # プロジェクト初期化
│   ├── setup-redmine.sh # Redmineセットアップ
│   └── notify-slack.sh  # Slack通知
├── templates/
│   └── issue-templates/ # Redmineチケットテンプレート
├── prompts/
│   └── system-prompt.md # AIシステムプロンプト
├── Makefile             # 開発タスク
├── .env.example         # 環境変数テンプレート
└── README.md            # プロジェクト概要
```
