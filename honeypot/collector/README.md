# Honeypot Collector

TCPレベルでの攻撃観測を行うコレクターです。

## アーキテクチャ概要

本プロジェクトはクリーンアーキテクチャの原則に基づき、以下のレイヤーで構成されています。

```
.
├── cmd/                # Driver / Framework (Main)
├── internal/
│   ├── entity/         # Domain (Business Objects)
│   ├── usecase/        # Application Logic (Business Rules)
│   └── infrastructure/ # Interface Adapters (External implementation)
└── Dockerfile          # Deployment configuration
```

## 各レイヤーの責務

### 1. Entity ([internal/entity](internal/entity))
純粋なドメインオブジェクトです。接続イベントの構造体を定義し、他のいかなるレイヤーにも依存しません。

### 2. Usecase ([internal/usecase](internal/usecase))
アプリケーション固有のビジネスルールを実装します。「SSH接続を受けたらバナーを決定する」「パケットから何を抽出するか決める」といった論理的な処理を担当します。入出力の具体的な手段（TCP, DB）からは切り離されており、高階関数やインターフェースを介して抽象化されています。

### 3. Infrastructure ([internal/infrastructure](internal/infrastructure))
永続化や外部通信の具体的な実装です。今回はコンソール出力へのモックリポジトリが実装されています。

### 4. Main ([cmd/collector](cmd/collector))
全体の構成（依存の注入）と、低レベルなネットワーク制御（TCPのポート監視、タイムアウト管理）を担当します。高階関数を使用してUsecaseをリスナーに注入します。
