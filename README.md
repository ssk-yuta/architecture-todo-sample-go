# Go Architecture Patterns - TODO API

4つの異なるアーキテクチャパターンで実装したTODO APIのモノレポジトリです。各アーキテクチャの特徴と実装の違いを比較できます。

## 📋 目次

- [概要](#概要)
- [アーキテクチャ一覧](#アーキテクチャ一覧)
- [クイックスタート](#クイックスタート)
- [API仕様](#api仕様)
- [使用例](#使用例)
- [開発方法](#開発方法)
- [アーキテクチャ比較](#アーキテクチャ比較)
- [技術スタック](#技術スタック)

## 🎯 概要

このプロジェクトは、同一のTODO APIを4つの異なるアーキテクチャパターンで実装し、それぞれの特徴と利点を理解できるようにしたものです。すべてのアーキテクチャで同じAPI仕様を実装しているため、外部からは同じように動作します。

## 🏗️ アーキテクチャ一覧

| アーキテクチャ | ポート | URL | 特徴 |
|------------|------|-----|------|
| **Layered** | 8080 | http://localhost:8080 | シンプルな3層構造。上から下への依存のみ |
| **Clean** | 8081 | http://localhost:8081 | 依存性逆転の原則を厳格に適用 |
| **Hexagonal** | 8082 | http://localhost:8082 | ポート&アダプターパターン。ドメイン中心 |
| **DDD** | 8083 | http://localhost:8083 | 値オブジェクト、コマンドパターン適用 |

## 🚀 クイックスタート

### 前提条件

- Go 1.21以上（推奨: 1.25+）
- Make（オプション）
- Docker & Docker Compose（オプション）

### 方法1: Makeを使用（推奨）

```bash
# すべての依存関係をダウンロード
make deps

# すべてのテストを実行
make test

# 個別のアーキテクチャを起動
make run-layered      # Layered Architecture (port 8080)
make run-clean        # Clean Architecture (port 8081)
make run-hexagonal    # Hexagonal Architecture (port 8082)
make run-ddd          # DDD Architecture (port 8083)

# すべてのアーキテクチャを同時起動
make run-all
```

### 方法2: 直接実行

```bash
# Layered Architecture
cd layered && go run main.go

# Clean Architecture
cd clean && go run main.go

# Hexagonal Architecture
cd hexagonal && go run main.go

# DDD Architecture
cd ddd && go run main.go
```

### 方法3: Dockerを使用

```bash
# すべてのサービスを起動
docker-compose up --build

# バックグラウンドで起動
docker-compose up -d

# 停止
docker-compose down
```

### 方法4: start.shを使用（インタラクティブ）

対話型のスタートスクリプトで、Goの環境確認、依存関係のダウンロード、テスト実行を自動で行います。

```bash
# スクリプトを実行可能にする（初回のみ）
chmod +x start.sh

# スタートスクリプトを実行
./start.sh
```

このスクリプトは以下を自動で実行します：
1. Goのインストール確認とバージョン表示
2. 依存関係の自動ダウンロード（`make deps`）
3. すべてのテストを実行（`make test`）
4. インタラクティブメニューで起動方法を選択：
   - すべてのアーキテクチャを同時起動
   - 個別のアーキテクチャを選択して起動

## 📡 API仕様

### Swagger UI

API仕様は **Swagger/OpenAPI 3.0** 形式で定義されています。

#### 🌐 オンラインで確認（GitHub Pages）

**📍 [Swagger UIを開く](https://ssk-yuta.github.io/architecture-todo-sample-go/)**

GitHub Pagesでホスティングされているため、インストール不要でAPI仕様を確認できます。

**自動デプロイ**: GitHub Actionsによりmainブランチへのプッシュ時に自動でデプロイされます。
[![Deploy to GitHub Pages](https://github.com/ssk-yuta/architecture-todo-sample-go/actions/workflows/deploy-pages.yml/badge.svg)](https://github.com/ssk-yuta/architecture-todo-sample-go/actions/workflows/deploy-pages.yml)

#### 🎯 ローカルでの確認

1. **ローカルHTTPサーバーを起動**:
   ```bash
   # プロジェクトルートで実行
   python3 -m http.server 8000
   ```

2. **ブラウザで開く**: http://localhost:8000/

3. **対話的にAPIをテスト**: Try it out機能で実際のAPIサーバーと通信可能

#### 📄 関連ファイル
- **API仕様**: [`swagger.yaml`](./swagger.yaml) - OpenAPI 3.0形式の完全な仕様
- **Swagger UI**: [`docs/swagger-ui/index.html`](./docs/swagger-ui/index.html) - 対話的なドキュメント
- **詳細仕様**: [`docs/API_SPECIFICATION.md`](./docs/API_SPECIFICATION.md) - 使用例とcurlコマンド

### エンドポイント

すべてのアーキテクチャで以下のエンドポイントが利用可能です：

#### 1. ヘルスチェック
```http
GET /health
```

**レスポンス:**
```json
{
  "status": "ok",
  "architecture": "layered"
}
```

#### 2. TODO一覧取得
```http
GET /todos
```

**レスポンス:**
```json
[
  {
    "id": 1,
    "title": "Go言語を学ぶ",
    "completed": false,
    "created_at": "2025-10-25T12:00:00Z",
    "updated_at": "2025-10-25T12:00:00Z"
  }
]
```

#### 3. TODO取得
```http
GET /todos/{id}
```

**レスポンス:** TODOオブジェクト（404 Not Found on error）

#### 4. TODO作成
```http
POST /todos
Content-Type: application/json

{
  "title": "新しいタスク"
}
```

**レスポンス:** 作成されたTODO（201 Created）

#### 5. TODO更新
```http
PUT /todos/{id}
Content-Type: application/json

{
  "title": "更新されたタスク",
  "completed": true
}
```

**レスポンス:** 更新されたTODO（200 OK）

#### 6. TODO削除
```http
DELETE /todos/{id}
```

**レスポンス:** 204 No Content

### エラーレスポンス

```json
{
  "error": "エラーメッセージ"
}
```

- **400 Bad Request**: バリデーションエラー、不正なリクエスト
- **404 Not Found**: リソースが見つからない
- **500 Internal Server Error**: サーバーエラー

## 💡 使用例

### curlを使用した基本操作

```bash
# ヘルスチェック
curl http://localhost:8080/health

# TODO一覧を取得
curl http://localhost:8080/todos

# 新しいTODOを作成
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"買い物に行く"}'

# IDが1のTODOを取得
curl http://localhost:8080/todos/1

# TODOを更新
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"買い物完了","completed":true}'

# TODOを削除
curl -X DELETE http://localhost:8080/todos/1
```

### 複数のアーキテクチャで同時テスト

```bash
# 全アーキテクチャでヘルスチェック
for port in 8080 8081 8082 8083; do
  echo "Port $port:"
  curl -s http://localhost:$port/health | jq
done

# 全アーキテクチャでTODO一覧を取得
for port in 8080 8081 8082 8083; do
  echo "Port $port - TODO Count:"
  curl -s http://localhost:$port/todos | jq 'length'
done
```

## 🛠️ 開発方法

### プロジェクト構成

```
.
├── layered/          # Layered Architecture
│   ├── domain/
│   ├── repository/
│   ├── service/
│   ├── handler/
│   └── main.go
├── clean/            # Clean Architecture
│   ├── entity/
│   ├── usecase/
│   ├── infrastructure/
│   ├── presentation/
│   └── main.go
├── hexagonal/        # Hexagonal Architecture
│   ├── domain/
│   ├── port/
│   ├── application/
│   ├── adapter/
│   └── main.go
├── ddd/              # DDD Architecture
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   ├── presentation/
│   └── main.go
├── docs/             # ドキュメント
├── go.work           # Go Workspaces設定
├── Makefile
├── docker-compose.yml
└── README.md
```

### テストの実行

```bash
# すべてのテストを実行
make test

# 個別のアーキテクチャをテスト
cd layered && go test ./... -v
cd clean && go test ./... -v
cd hexagonal && go test ./... -v
cd ddd && go test ./... -v

# カバレッジ付きでテスト
cd layered && go test ./... -cover
```

### ビルド

```bash
# すべてのアーキテクチャをビルド
make build

# ビルド成果物は bin/ ディレクトリに生成されます
./bin/layered
./bin/clean
./bin/hexagonal
./bin/ddd
```

### クリーンアップ

```bash
# ビルド成果物を削除
make clean
```

## 📊 アーキテクチャ比較

### 構造の比較

| 要素 | Layered | Clean | Hexagonal | DDD |
|-----|---------|-------|-----------|-----|
| **IF定義場所** | domain | usecase | port | domain |
| **ビジネスロジック** | service | entity | domain | entity |
| **リポジトリ実装** | repository | infrastructure | adapter | infrastructure |
| **HTTPハンドラー** | handler | presentation | adapter/http | presentation |
| **値オブジェクト** | なし | なし | なし | あり |
| **DTO** | なし | なし | あり | あり |

### 特徴の比較

#### Layered Architecture
- ✅ **メリット**: シンプルで理解しやすい、学習コストが低い
- ❌ **デメリット**: 上位層が下位層に強く依存、テストが難しい場合がある
- 🎯 **適用場面**: 小〜中規模プロジェクト、シンプルなCRUDアプリ

#### Clean Architecture
- ✅ **メリット**: 依存性逆転でテストが容易、外部技術に依存しない
- ❌ **デメリット**: 初期学習コストが高い、小規模では過剰設計になりがち
- 🎯 **適用場面**: 中〜大規模プロジェクト、長期メンテナンスが必要なシステム

#### Hexagonal Architecture
- ✅ **メリット**: ドメインが完全に独立、アダプターの交換が容易
- ❌ **デメリット**: ポートとアダプターの設計が難しい、ボイラープレートが多い
- 🎯 **適用場面**: 複数のインターフェース（CLI、API、UI）を持つシステム

#### DDD Architecture
- ✅ **メリット**: ドメインモデルが豊か、ビジネスロジックを正確に表現
- ❌ **デメリット**: 最も複雑、ドメイン設計のスキルが必要
- 🎯 **適用場面**: 複雑なビジネスルールを持つシステム、大規模プロジェクト

### 依存関係の方向

```
Layered:
handler → service → repository → domain

Clean:
entity ← usecase → infrastructure/presentation

Hexagonal:
domain ← port ← application ← adapter

DDD:
domain ← application → infrastructure/presentation
```

## 🔧 技術スタック

- **言語**: Go 1.25.3
- **HTTPルーター**: gorilla/mux v1.8.1
- **ストレージ**: インメモリ（sync.RWMutex）
- **テスト**: Go標準テスト + httptest
- **CORS**: 全オリジン許可設定
- **ログ**: Go標準log

## 📚 ドキュメント

詳細なドキュメントは[docs/](./docs)ディレクトリにあります：

- [アーキテクチャ詳細比較](./docs/ARCHITECTURE_COMPARISON.md)
- [API仕様（OpenAPI 3.0）](./docs/API_SPECIFICATION.md)
- [開発者向けクイックリファレンス](./QUICK_REFERENCE.md)

## 🤝 コントリビューション

このプロジェクトは学習目的で作成されています。Issue、Pull Requestは歓迎します。

## 📝 ライセンス

MIT License

## 🙏 謝辞

このプロジェクトは、各種アーキテクチャパターンの学習教材として作成されました。
