# アーキテクチャ詳細比較

各アーキテクチャパターンの詳細な比較と実装の違いを説明します。

## 目次

- [1. Layered Architecture](#1-layered-architecture)
- [2. Clean Architecture](#2-clean-architecture)
- [3. Hexagonal Architecture](#3-hexagonal-architecture)
- [4. DDD Architecture](#4-ddd-architecture)
- [比較表](#比較表)
- [どのアーキテクチャを選ぶべきか](#どのアーキテクチャを選ぶべきか)

---

## 1. Layered Architecture

### 概要

最もシンプルで伝統的なアーキテクチャパターン。アプリケーションを水平方向に層に分割します。

### 構造

```
layered/
├── domain/          # エンティティとリポジトリIF
├── repository/      # リポジトリ実装
├── service/         # ビジネスロジック
├── handler/         # HTTPハンドラー
└── main.go          # エントリーポイント
```

### 依存関係の方向

```
handler → service → repository → domain
```

**ルール**: 上位層は下位層に依存できるが、下位層は上位層を知らない

### コード例

**domain/todo.go**
```go
type Todo struct {
    ID        int
    Title     string
    Completed bool
    // ...
}

func (t *Todo) Validate() error {
    if strings.TrimSpace(t.Title) == "" {
        return ErrEmptyTitle
    }
    return nil
}
```

**domain/repository.go**
```go
type TodoRepository interface {
    FindAll() ([]*Todo, error)
    Create(todo *Todo) (*Todo, error)
    // ...
}
```

**service/todo_service.go**
```go
type TodoService struct {
    repo domain.TodoRepository
}

func (s *TodoService) Create(title string) (*domain.Todo, error) {
    todo := &domain.Todo{Title: title, Completed: false}
    if err := todo.Validate(); err != nil {
        return nil, err
    }
    return s.repo.Create(todo)
}
```

### メリット

- ✅ シンプルで理解しやすい
- ✅ 学習コストが低い
- ✅ 小規模プロジェクトに最適
- ✅ 開発速度が速い

### デメリット

- ❌ 上位層が下位層に強く依存
- ❌ インフラ層の変更が上位層に影響
- ❌ テストのためのモック作成が煩雑になることがある
- ❌ ビジネスロジックがサービス層に散在しがち

### 適用場面

- 小〜中規模のCRUDアプリケーション
- 短期間で開発が必要なプロジェクト
- チームメンバーの経験が浅い場合
- ビジネスロジックが単純な場合

---

## 2. Clean Architecture

### 概要

Uncle Bob（Robert C. Martin）が提唱したアーキテクチャ。**依存性逆転の原則**を厳格に適用し、ビジネスロジックを外部技術から完全に独立させます。

### 構造

```
clean/
├── entity/          # エンティティ（最内層）
├── usecase/         # ユースケース + リポジトリIF
├── infrastructure/  # 外部技術実装
├── presentation/    # UIやAPI
└── main.go
```

### 依存関係の方向

```
entity ← usecase → infrastructure
              ↓
         presentation
```

**ルール**: 依存は常に内側（entity）に向かう

### コード例

**entity/todo.go**
```go
type Todo struct {
    ID        int
    Title     string
    Completed bool
}

func (t *Todo) Validate() error {
    if strings.TrimSpace(t.Title) == "" {
        return ErrEmptyTitle
    }
    return nil
}
```

**usecase/interface.go**（依存性逆転のキーポイント）
```go
// ユースケース層でインターフェースを定義
type TodoRepository interface {
    FindAll() ([]*entity.Todo, error)
    Create(todo *entity.Todo) (*entity.Todo, error)
}
```

**usecase/todo_interactor.go**
```go
type TodoInteractor struct {
    repo TodoRepository  // インターフェースに依存
}

func (i *TodoInteractor) Create(title string) (*entity.Todo, error) {
    todo := &entity.Todo{Title: title, Completed: false}
    if err := todo.Validate(); err != nil {
        return nil, err
    }
    return i.repo.Create(todo)
}
```

**infrastructure/todo_repository.go**（外側で実装）
```go
type InMemoryTodoRepository struct {
    // ...
}

// usecase.TodoRepository インターフェースを実装
func (r *InMemoryTodoRepository) Create(todo *entity.Todo) (*entity.Todo, error) {
    // 実装
}
```

### メリット

- ✅ ビジネスロジックが外部技術から完全に独立
- ✅ テストが非常に容易（モックを簡単に作成可能）
- ✅ データベースやフレームワークの交換が容易
- ✅ 長期的なメンテナンス性が高い

### デメリット

- ❌ 初期学習コストが高い
- ❌ 小規模プロジェクトでは過剰設計
- ❌ ボイラープレートコードが増える
- ❌ レイヤー間のデータ変換が必要になることがある

### 適用場面

- 中〜大規模プロジェクト
- 長期間メンテナンスされるシステム
- 外部技術の変更可能性が高い場合
- 高いテストカバレッジが求められる場合

---

## 3. Hexagonal Architecture

### 概要

Alistair Cockburnが提唱した「ポート&アダプター」パターン。ドメインを中心に置き、外部とのやり取りをポート（インターフェース）とアダプター（実装）で明確に分離します。

### 構造

```
hexagonal/
├── domain/          # ドメインモデル（中心）
├── port/            # ポート（IF定義）
├── application/     # アプリケーションサービス
├── adapter/         # アダプター（実装）
│   ├── repository.go  # データ永続化アダプター
│   └── http.go        # HTTPアダプター + DTO
└── main.go
```

### 依存関係の方向

```
       domain (中心)
          ↑
       port (IF)
          ↑
    application
          ↑
       adapter
```

### コード例

**domain/todo.go**（リッチなドメインモデル）
```go
type Todo struct {
    ID        int
    Title     string
    Completed bool
}

// ドメインメソッドが豊富
func (t *Todo) Validate() error { /*...*/ }
func (t *Todo) MarkAsCompleted() { t.Completed = true }
func (t *Todo) MarkAsIncomplete() { t.Completed = false }
func (t *Todo) UpdateTitle(title string) error { /*...*/ }
```

**port/port.go**（ポート定義）
```go
// ドライビングポート（入力）
type TodoService interface {
    GetAll() ([]*domain.Todo, error)
    Create(title string) (*domain.Todo, error)
}

// ドリブンポート（出力）
type TodoRepository interface {
    FindAll() ([]*domain.Todo, error)
    Save(todo *domain.Todo) (*domain.Todo, error)
}
```

**application/todo_service.go**（ポート実装）
```go
type TodoAppService struct {
    repo port.TodoRepository
}

// port.TodoService を実装
func (s *TodoAppService) Create(title string) (*domain.Todo, error) {
    todo := &domain.Todo{Title: title}
    if err := todo.Validate(); err != nil {
        return nil, err
    }
    return s.repo.Save(todo)
}
```

**adapter/http.go**（HTTPアダプター + DTO）
```go
type TodoHTTPAdapter struct {
    service port.TodoService
}

type CreateTodoRequest struct {  // DTO
    Title string `json:"title"`
}

func (a *TodoHTTPAdapter) CreateTodo(w http.ResponseWriter, r *http.Request) {
    var req CreateTodoRequest
    json.NewDecoder(r.Body).Decode(&req)

    todo, err := a.service.Create(req.Title)
    // レスポンス処理
}
```

### メリット

- ✅ ドメインが完全に独立
- ✅ アダプターの交換が非常に容易（CLI、Web、gRPCなど）
- ✅ テストが容易（ポートをモック）
- ✅ ポートとアダプターの役割が明確

### デメリット

- ❌ ポートとアダプターの設計が難しい
- ❌ ボイラープレートが多い
- ❌ DTOとドメインモデルの変換が必要
- ❌ 初見では理解しにくい

### 適用場面

- 複数のインターフェース（UI、CLI、API）を持つシステム
- インフラ層の変更頻度が高い場合
- ドメインロジックが複雑な場合
- マイクロサービスアーキテクチャ

---

## 4. DDD Architecture

### 概要

Domain-Driven Design（ドメイン駆動設計）。Eric Evansが提唱した設計手法。値オブジェクト、エンティティ、集約、コマンドパターンなどを使用してドメインモデルを豊かに表現します。

### 構造

```
ddd/
├── domain/
│   ├── value_object.go  # 値オブジェクト
│   ├── todo.go          # エンティティ（集約ルート）
│   └── repository.go    # リポジトリIF
├── application/
│   └── todo_service.go  # コマンド + アプリケーションサービス
├── infrastructure/
│   └── todo_repository.go
├── presentation/
│   └── todo_controller.go
└── main.go
```

### 依存関係の方向

```
domain ← application → infrastructure
              ↓
         presentation
```

### コード例

**domain/value_object.go**（値オブジェクト）
```go
type TodoTitle struct {
    value string
}

// 不変条件を保証
func NewTodoTitle(value string) (TodoTitle, error) {
    trimmed := strings.TrimSpace(value)
    if trimmed == "" {
        return TodoTitle{}, ErrEmptyTitle
    }
    return TodoTitle{value: trimmed}, nil
}

func (t TodoTitle) String() string {
    return t.value
}

func (t TodoTitle) Equals(other TodoTitle) bool {
    return t.value == other.value
}
```

```go
type TodoID struct {
    value int
}

func NewTodoID(value int) (TodoID, error) {
    if value <= 0 {
        return TodoID{}, ErrInvalidTodoID
    }
    return TodoID{value: value}, nil
}
```

**domain/todo.go**（エンティティ - 集約ルート）
```go
type Todo struct {
    id        TodoID
    title     TodoTitle
    completed bool
    createdAt time.Time
    updatedAt time.Time
}

// ファクトリメソッド
func NewTodo(title TodoTitle) *Todo {
    now := time.Now()
    return &Todo{
        title:     title,
        completed: false,
        createdAt: now,
        updatedAt: now,
    }
}

// ドメインメソッド
func (t *Todo) ChangeTitle(newTitle TodoTitle) error {
    t.title = newTitle
    t.updatedAt = time.Now()
    return nil
}

func (t *Todo) MarkAsCompleted() {
    t.completed = true
    t.updatedAt = time.Now()
}
```

**application/todo_service.go**（コマンドパターン）
```go
// コマンドオブジェクト
type CreateTodoCommand struct {
    Title string
}

type UpdateTodoCommand struct {
    ID        domain.TodoID
    Title     *string
    Completed *bool
}

// アプリケーションサービス
type TodoApplicationService struct {
    repo domain.TodoRepository
}

func (s *TodoApplicationService) CreateTodo(cmd CreateTodoCommand) (*TodoDTO, error) {
    // 値オブジェクト作成
    title, err := domain.NewTodoTitle(cmd.Title)
    if err != nil {
        return nil, err
    }

    // エンティティ作成
    todo := domain.NewTodo(title)

    // ID割り当て
    id, _ := s.repo.NextID()
    todo.SetID(id)

    // 保存
    s.repo.Save(todo)

    return s.toDTO(todo), nil
}
```

### メリット

- ✅ ドメインモデルが非常に豊か
- ✅ ビジネスルールをコードで正確に表現
- ✅ 値オブジェクトによる不変条件の保証
- ✅ コマンドパターンで意図が明確

### デメリット

- ❌ 最も複雑で学習コストが高い
- ❌ ドメイン設計のスキルが必要
- ❌ オーバーエンジニアリングになりやすい
- ❌ 実装量が多い

### 適用場面

- 複雑なビジネスルールを持つシステム
- ドメインエキスパートとの協業が可能
- 大規模プロジェクト
- 長期間の運用が見込まれるシステム

---

## 比較表

### 複雑度とメリット

| アーキテクチャ | 複雑度 | 学習コスト | テスト容易性 | メンテナンス性 | 適用規模 |
|------------|------|---------|----------|-----------|---------|
| Layered | ⭐ | ⭐ | ⭐⭐ | ⭐⭐ | 小〜中 |
| Clean | ⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ | 中〜大 |
| Hexagonal | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | 中〜大 |
| DDD | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | 大 |

### 実装の違い

| 要素 | Layered | Clean | Hexagonal | DDD |
|-----|---------|-------|-----------|-----|
| エンティティ | シンプル | シンプル | メソッド豊富 | 非常に豊富 |
| 値オブジェクト | なし | なし | なし | **あり** |
| IF定義場所 | domain | **usecase** | **port** | domain |
| DTO使用 | なし | なし | **あり** | **あり** |
| コマンドパターン | なし | なし | なし | **あり** |
| 依存性逆転 | 部分的 | **完全** | **完全** | **完全** |

---

## どのアーキテクチャを選ぶべきか

### フローチャート

```
プロジェクトの規模は？
│
├─ 小規模（CRUD中心） → Layered Architecture
│
├─ 中規模
│  │
│  ├─ ビジネスロジックがシンプル → Clean Architecture
│  │
│  └─ 複数のUI/インターフェース → Hexagonal Architecture
│
└─ 大規模
   │
   ├─ ビジネスルールが複雑 → DDD Architecture
   │
   └─ 技術的な複雑性が高い → Hexagonal Architecture
```

### 推奨基準

#### Layered Architectureを選ぶべき場合
- チームが小規模（1〜3人）
- 開発期間が短い（1〜3ヶ月）
- ビジネスロジックが単純なCRUD
- 技術的な負債が許容される範囲

#### Clean Architectureを選ぶべき場合
- チームが中規模（3〜10人）
- 長期間のメンテナンスが必要
- テストカバレッジが重要
- 外部技術（DB、フレームワーク）の変更可能性がある

#### Hexagonal Architectureを選ぶべき場合
- 複数のインターフェース（Web、CLI、gRPC）
- マイクロサービス
- ドメインロジックが中程度に複雑
- インフラ層の変更頻度が高い

#### DDD Architectureを選ぶべき場合
- チームが大規模（10人以上）
- ビジネスルールが非常に複雑
- ドメインエキスパートとの協業が可能
- 長期的なプロジェクト（3年以上）

---

## 実装時のヒント

### Layered → Clean への移行
1. リポジトリインターフェースをusecaseに移動
2. entityを作成しビジネスロジックを移動
3. serviceをinteractorにリネーム

### Clean → Hexagonal への移行
1. usecaseをportにリネーム
2. DTOを導入
3. アダプターを明示的に分離

### Hexagonal → DDD への移行
1. 値オブジェクトを抽出
2. コマンドオブジェクトを導入
3. エンティティを集約ルートとして設計

---

## まとめ

| アーキテクチャ | 一言で言うと | キーワード |
|------------|-----------|----------|
| **Layered** | シンプルで実用的 | 3層、上から下への依存 |
| **Clean** | テストしやすく保守的 | 依存性逆転、内側へ依存 |
| **Hexagonal** | 交換可能で柔軟 | ポート&アダプター、中心はドメイン |
| **DDD** | ビジネスを正確に表現 | 値オブジェクト、集約、ユビキタス言語 |

**重要**: アーキテクチャは手段であり目的ではありません。プロジェクトの要件、チームのスキル、期間を考慮して適切なパターンを選択してください。
