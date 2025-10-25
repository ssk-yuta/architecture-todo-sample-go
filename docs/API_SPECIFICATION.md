# TODO API Specification (OpenAPI 3.0)

```yaml
openapi: 3.0.0
info:
  title: TODO API - Architecture Patterns
  description: |
    4つの異なるアーキテクチャパターンで実装されたTODO APIの仕様書。
    全てのアーキテクチャで同一のAPI仕様を実装しています。
  version: 1.0.0
  contact:
    name: Architecture Patterns Project
  license:
    name: MIT

servers:
  - url: http://localhost:8080
    description: Layered Architecture
  - url: http://localhost:8081
    description: Clean Architecture
  - url: http://localhost:8082
    description: Hexagonal Architecture
  - url: http://localhost:8083
    description: DDD Architecture

tags:
  - name: health
    description: ヘルスチェック
  - name: todos
    description: TODO管理

paths:
  /health:
    get:
      summary: ヘルスチェック
      description: サービスの稼働状態を確認します
      tags:
        - health
      responses:
        '200':
          description: サービスが正常に稼働中
          content:
            application/json:
              schema:
                type: object
                properties:
                  status:
                    type: string
                    example: ok
                  architecture:
                    type: string
                    enum: [layered, clean, hexagonal, ddd]
                    example: layered

  /todos:
    get:
      summary: TODO一覧取得
      description: 全てのTODOを取得します
      tags:
        - todos
      responses:
        '200':
          description: TODO一覧
          content:
            application/json:
              schema:
                type: array
                items:
                  $ref: '#/components/schemas/Todo'
        '500':
          $ref: '#/components/responses/InternalServerError'

    post:
      summary: TODO作成
      description: 新しいTODOを作成します
      tags:
        - todos
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateTodoRequest'
      responses:
        '201':
          description: TODOが正常に作成されました
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Todo'
        '400':
          $ref: '#/components/responses/BadRequest'
        '500':
          $ref: '#/components/responses/InternalServerError'

  /todos/{id}:
    parameters:
      - $ref: '#/components/parameters/TodoId'

    get:
      summary: TODO取得
      description: 指定されたIDのTODOを取得します
      tags:
        - todos
      responses:
        '200':
          description: TODO詳細
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Todo'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/InternalServerError'

    put:
      summary: TODO更新
      description: 指定されたIDのTODOを更新します
      tags:
        - todos
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UpdateTodoRequest'
      responses:
        '200':
          description: TODOが正常に更新されました
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Todo'
        '400':
          $ref: '#/components/responses/BadRequest'
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/InternalServerError'

    delete:
      summary: TODO削除
      description: 指定されたIDのTODOを削除します
      tags:
        - todos
      responses:
        '204':
          description: TODOが正常に削除されました
        '404':
          $ref: '#/components/responses/NotFound'
        '500':
          $ref: '#/components/responses/InternalServerError'

components:
  parameters:
    TodoId:
      name: id
      in: path
      description: TODO ID
      required: true
      schema:
        type: integer
        format: int64
        minimum: 1
      example: 1

  schemas:
    Todo:
      type: object
      properties:
        id:
          type: integer
          format: int64
          description: TODO ID
          example: 1
        title:
          type: string
          description: TODOのタイトル
          example: "買い物に行く"
        completed:
          type: boolean
          description: 完了フラグ
          example: false
        created_at:
          type: string
          format: date-time
          description: 作成日時（RFC3339形式）
          example: "2025-10-25T12:00:00Z"
        updated_at:
          type: string
          format: date-time
          description: 更新日時（RFC3339形式）
          example: "2025-10-25T12:00:00Z"
      required:
        - id
        - title
        - completed
        - created_at
        - updated_at

    CreateTodoRequest:
      type: object
      properties:
        title:
          type: string
          description: TODOのタイトル
          minLength: 1
          example: "新しいタスク"
      required:
        - title

    UpdateTodoRequest:
      type: object
      properties:
        title:
          type: string
          description: TODOのタイトル（省略可）
          minLength: 1
          example: "更新されたタスク"
        completed:
          type: boolean
          description: 完了フラグ（省略可）
          example: true
      description: titleとcompletedの両方またはいずれかを指定

    ErrorResponse:
      type: object
      properties:
        error:
          type: string
          description: エラーメッセージ
          example: "todo not found"
      required:
        - error

  responses:
    BadRequest:
      description: リクエストが不正です
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/ErrorResponse'
          examples:
            emptyTitle:
              summary: タイトルが空
              value:
                error: "title cannot be empty"
            invalidJson:
              summary: 不正なJSON
              value:
                error: "invalid character '}' looking for beginning of value"

    NotFound:
      description: 指定されたリソースが見つかりません
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/ErrorResponse'
          example:
            error: "todo not found"

    InternalServerError:
      description: サーバー内部エラー
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/ErrorResponse'
          example:
            error: "internal server error"
```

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
