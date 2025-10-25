# TODO API Specification

## 📄 API仕様書

### Swagger/OpenAPI形式

API仕様は **OpenAPI 3.0** 形式で定義されています：
- **仕様ファイル**: [`../swagger.yaml`](../swagger.yaml)
- **Swagger UI**: [`swagger-ui/index.html`](swagger-ui/index.html)

### Swagger UIでの確認方法

1. **ローカルHTTPサーバーを起動**（CORSエラーを回避するため）:
   ```bash
   # プロジェクトルートで実行
   python3 -m http.server 8000
   # または
   npx http-server -p 8000
   ```

2. **ブラウザでSwagger UIを開く**:
   ```
   http://localhost:8000/docs/swagger-ui/
   ```

3. **Try it out機能**:
   - 各エンドポイントの「Try it out」ボタンをクリック
   - パラメータを入力して「Execute」をクリック
   - 実際のAPIサーバーが起動していれば、直接テスト可能

### API概要

| エンドポイント | メソッド | 説明 |
|-------------|---------|------|
| `/health` | GET | ヘルスチェック |
| `/todos` | GET | TODO一覧取得 |
| `/todos` | POST | TODO作成 |
| `/todos/{id}` | GET | TODO取得 |
| `/todos/{id}` | PUT | TODO更新 |
| `/todos/{id}` | DELETE | TODO削除 |

### サーバー

4つの異なるアーキテクチャで同一のAPIを提供：

| アーキテクチャ | URL |
|-------------|-----|
| Layered | http://localhost:8080 |
| Clean | http://localhost:8081 |
| Hexagonal | http://localhost:8082 |
| DDD | http://localhost:8083 |

## 使用例

### curlコマンド例

#### 1. ヘルスチェック

```bash
curl -X GET http://localhost:8080/health
```

**レスポンス:**
```json
{
  "status": "ok",
  "architecture": "layered"
}
```

#### 2. TODO一覧取得

```bash
curl -X GET http://localhost:8080/todos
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
  },
  {
    "id": 2,
    "title": "クリーンアーキテクチャを理解する",
    "completed": false,
    "created_at": "2025-10-25T12:01:00Z",
    "updated_at": "2025-10-25T12:01:00Z"
  },
  {
    "id": 3,
    "title": "API実装を完了する",
    "completed": true,
    "created_at": "2025-10-25T12:02:00Z",
    "updated_at": "2025-10-25T12:03:00Z"
  }
]
```

#### 3. TODO取得

```bash
curl -X GET http://localhost:8080/todos/1
```

**レスポンス:**
```json
{
  "id": 1,
  "title": "Go言語を学ぶ",
  "completed": false,
  "created_at": "2025-10-25T12:00:00Z",
  "updated_at": "2025-10-25T12:00:00Z"
}
```

#### 4. TODO作成

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"買い物に行く"}'
```

**レスポンス (201 Created):**
```json
{
  "id": 4,
  "title": "買い物に行く",
  "completed": false,
  "created_at": "2025-10-25T13:00:00Z",
  "updated_at": "2025-10-25T13:00:00Z"
}
```

#### 5. TODO更新（タイトルのみ）

```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Goマスターになる"}'
```

**レスポンス:**
```json
{
  "id": 1,
  "title": "Goマスターになる",
  "completed": false,
  "created_at": "2025-10-25T12:00:00Z",
  "updated_at": "2025-10-25T14:00:00Z"
}
```

#### 6. TODO更新（完了フラグのみ）

```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'
```

**レスポンス:**
```json
{
  "id": 1,
  "title": "Goマスターになる",
  "completed": true,
  "created_at": "2025-10-25T12:00:00Z",
  "updated_at": "2025-10-25T14:10:00Z"
}
```

#### 7. TODO更新（両方）

```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"完了したタスク","completed":true}'
```

#### 8. TODO削除

```bash
curl -X DELETE http://localhost:8080/todos/1
```

**レスポンス:** 204 No Content（レスポンスボディなし）

### エラーケース例

#### 1. タイトルが空の場合

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":""}'
```

**レスポンス (400 Bad Request):**
```json
{
  "error": "title cannot be empty"
}
```

#### 2. 存在しないTODOを取得

```bash
curl -X GET http://localhost:8080/todos/9999
```

**レスポンス (404 Not Found):**
```json
{
  "error": "todo not found"
}
```

#### 3. 不正なJSON

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{invalid json}'
```

**レスポンス (400 Bad Request):**
```json
{
  "error": "invalid character 'i' looking for beginning of value"
}
```

## 初期データ

サーバー起動時に以下の3件のTODOが自動的に作成されます：

1. **ID: 1**
   - title: "Go言語を学ぶ"
   - completed: false

2. **ID: 2**
   - title: "クリーンアーキテクチャを理解する"
   - completed: false

3. **ID: 3**
   - title: "API実装を完了する"
   - completed: true

## CORS設定

すべてのアーキテクチャでCORSが有効化されています：

- **Access-Control-Allow-Origin**: `*`
- **Access-Control-Allow-Methods**: `GET, POST, PUT, DELETE, OPTIONS`
- **Access-Control-Allow-Headers**: `Content-Type`

## HTTPステータスコード

| コード | 説明 | 発生するケース |
|-------|------|-------------|
| 200 | OK | 取得・更新成功 |
| 201 | Created | 作成成功 |
| 204 | No Content | 削除成功 |
| 400 | Bad Request | バリデーションエラー、不正なJSON |
| 404 | Not Found | リソースが見つからない |
| 500 | Internal Server Error | サーバー内部エラー |

## バリデーションルール

### タイトル
- **必須**: はい
- **最小長**: 1文字（空白のみは不可）
- **トリム**: 前後の空白は自動削除

### 完了フラグ
- **型**: boolean
- **デフォルト**: false（新規作成時）

## 実装の違い

全てのアーキテクチャで同じAPI仕様を実装していますが、内部実装は異なります：

| アーキテクチャ | 特徴的な実装 |
|------------|-----------|
| Layered | シンプルなHTTPハンドラー |
| Clean | コントローラー層での変換 |
| Hexagonal | HTTPアダプター + DTO変換 |
| DDD | コマンドオブジェクト + DTO変換 |

詳細は [ARCHITECTURE_COMPARISON.md](./ARCHITECTURE_COMPARISON.md) を参照してください。
