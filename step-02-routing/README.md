# Step 02: ルーティング

## 📝 概要

Ginのルーティング機能を使って、RESTful APIのエンドポイントを設計します。パスパラメータ、クエリパラメータ、HTTPメソッドの使い分け、ルートグループによる整理を学びます。

## ✅ メリット

### 1. **高速なルーティング**
- Radix Tree（基数木）ベースのルーター
- O(log n) の検索時間複雑度
- 数万のルートでも高速に動作

### 2. **柔軟なパス定義**
- パスパラメータ: `/user/:id`
- ワイルドカード: `/files/*filepath`
- 静的パスとの自動優先順位付け

### 3. **RESTful設計のサポート**
- HTTPメソッドごとの明確な定義
- リソース指向の設計が容易
- 一貫性のあるAPI構造

### 4. **ルートグループ機能**
- エンドポイントの論理的なグループ化
- グループ単位でのミドルウェア適用
- バージョニングの実装が簡単

### 5. **型安全なパラメータ取得**
- パラメータの自動抽出
- 明確なエラーハンドリング
- デフォルト値の設定が可能

## ⚠️ デメリット

### 1. **ルート定義の重複チェックが必要**
```go
// 実行時パニックを引き起こす
r.GET("/user/:id", handler1)
r.GET("/user/:name", handler2) // パニック: 重複パターン
```

### 2. **パスパラメータとワイルドカードの制約**
- 同じセグメントでパラメータとワイルドカードは併用不可
- `/user/:id/profile` と `/user/admin/profile` の優先順位に注意

### 3. **複雑なルーティングロジックには不向き**
- 正規表現ベースのルーティングは標準サポートなし
- 複雑な条件分岐は手動実装が必要

### 4. **大規模API設計時の管理コスト**
- ルート数が増えると管理が複雑化
- ドキュメント化とメンテナンスが重要

## 🔬 技術的原理

### Radix Tree によるルーティング

Ginは各HTTPメソッドごとにRadix Tree（基数木）を構築します：

```
GET ツリー:
/
├─ user/
│  ├─ :id/
│  │  └─ profile
│  └─ list
├─ api/
│  └─ v1/
│     ├─ posts/
│     └─ comments/
└─ static/
   └─ *filepath
```

**検索アルゴリズム：**
1. リクエストパスを先頭から走査
2. 最長一致するプレフィックスを探索
3. パラメータ部分を抽出して `gin.Context.Params` に格納
4. 対応するハンドラーを実行

**優先順位：**
1. 静的パス（完全一致）
2. パスパラメータ（`:name`）
3. ワイルドカード（`*name`）

### パラメータの抽出

#### パスパラメータ
```go
// ルート定義: /user/:id
// リクエスト: /user/123

type Param struct {
    Key   string  // "id"
    Value string  // "123"
}

// Context.Params []Param に格納される
```

#### クエリパラメータ
```go
// リクエスト: /search?q=golang&limit=10

// 内部で net/url.Values を使用
// map[string][]string として解析される
```

### ルートグループの実装

```go
type RouterGroup struct {
    Handlers HandlersChain
    basePath string
    engine   *Engine
}
```

ルートグループは：
- ミドルウェアチェーンを継承
- ベースパスを連結
- 階層的な構造を実現

## 💡 ユースケース

### 1. **RESTful API設計**
```go
// ユーザーリソース
GET    /api/v1/users       // 一覧取得
POST   /api/v1/users       // 新規作成
GET    /api/v1/users/:id   // 詳細取得
PUT    /api/v1/users/:id   // 更新
DELETE /api/v1/users/:id   // 削除
```

### 2. **バージョニング**
```go
v1 := r.Group("/api/v1")
v2 := r.Group("/api/v2")

// 異なるバージョンで異なる実装
v1.GET("/users", getUsersV1)
v2.GET("/users", getUsersV2)
```

### 3. **管理画面とAPI分離**
```go
api := r.Group("/api")
{
    api.GET("/posts", getPosts)
    api.POST("/posts", createPost)
}

admin := r.Group("/admin")
{
    admin.GET("/dashboard", showDashboard)
    admin.GET("/users", manageUsers)
}
```

### 4. **静的ファイル配信**
```go
r.Static("/assets", "./public/assets")
r.StaticFile("/favicon.ico", "./public/favicon.ico")
r.StaticFS("/static", http.Dir("./static"))
```

### 5. **ファイルダウンロード**
```go
r.GET("/files/*filepath", func(c *gin.Context) {
    filepath := c.Param("filepath")
    c.File("./uploads" + filepath)
})
```

## 🚀 実装例

`main.go` を参照してください。

### 実装の詳細解説

#### 1. パスパラメータの使用
```go
r.GET("/user/:id", func(c *gin.Context) {
    id := c.Param("id")
    // :id で定義したパラメータを取得
})
```

**パラメータの変換：**
```go
// 文字列から整数への変換
id, err := strconv.Atoi(c.Param("id"))
if err != nil {
    c.JSON(400, gin.H{"error": "Invalid ID"})
    return
}
```

#### 2. クエリパラメータの取得
```go
// リクエスト: /search?q=golang&page=2

q := c.Query("q")                    // "golang"
page := c.DefaultQuery("page", "1")  // "2" (デフォルト: "1")
limit, exists := c.GetQuery("limit") // exists = false
```

#### 3. 複数のパラメータ
```go
r.GET("/user/:id/post/:postId", func(c *gin.Context) {
    userId := c.Param("id")
    postId := c.Param("postId")
    // /user/123/post/456
})
```

#### 4. HTTPメソッドの使い分け
```go
// GET: データ取得（冪等、安全）
r.GET("/posts", listPosts)

// POST: 新規作成（非冪等）
r.POST("/posts", createPost)

// PUT: 完全更新（冪等）
r.PUT("/posts/:id", updatePost)

// PATCH: 部分更新（非冪等）
r.PATCH("/posts/:id", patchPost)

// DELETE: 削除（冪等）
r.DELETE("/posts/:id", deletePost)
```

#### 5. ルートグループの活用
```go
api := r.Group("/api/v1")
{
    users := api.Group("/users")
    {
        users.GET("", listUsers)
        users.GET("/:id", getUser)
        users.POST("", createUser)
        users.PUT("/:id", updateUser)
        users.DELETE("/:id", deleteUser)
    }

    posts := api.Group("/posts")
    {
        posts.GET("", listPosts)
        posts.GET("/:id", getPost)
    }
}
```

**生成されるパス：**
- `GET /api/v1/users`
- `GET /api/v1/users/:id`
- `POST /api/v1/users`
- `GET /api/v1/posts`
- 等

#### 6. ワイルドカードの使用
```go
// *filepath は残りのパス全体をキャプチャ
r.GET("/files/*filepath", func(c *gin.Context) {
    filepath := c.Param("filepath")
    // /files/docs/api/v1.pdf → filepath = "/docs/api/v1.pdf"
})
```

## 🧪 動作確認

### 1. サーバーの起動
```bash
cd step-02-routing
go mod init step-02-routing
go mod tidy
go run main.go
```

### 2. エンドポイントのテスト

#### パスパラメータ
```bash
# ユーザー詳細取得
curl http://localhost:8080/user/123

# ユーザーの投稿取得
curl http://localhost:8080/user/123/post/456
```

#### クエリパラメータ
```bash
# 検索（クエリあり）
curl "http://localhost:8080/search?q=golang&page=2"

# 検索（デフォルト値使用）
curl "http://localhost:8080/search?q=gin"
```

#### HTTPメソッド
```bash
# 一覧取得
curl http://localhost:8080/api/v1/users

# 詳細取得
curl http://localhost:8080/api/v1/users/1

# 新規作成
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John", "email": "john@example.com"}'

# 更新
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john.doe@example.com"}'

# 削除
curl -X DELETE http://localhost:8080/api/v1/users/1
```

#### ルートグループ
```bash
# APIエンドポイント
curl http://localhost:8080/api/v1/posts
curl http://localhost:8080/api/v1/posts/1

# 管理画面エンドポイント
curl http://localhost:8080/admin/dashboard
curl http://localhost:8080/admin/users
```

#### ワイルドカード
```bash
# ファイルパス
curl http://localhost:8080/files/documents/report.pdf
curl http://localhost:8080/files/images/logo.png
```

### 3. 期待されるレスポンス

**GET /user/123**
```json
{
    "id": "123",
    "name": "User 123",
    "profile_url": "/user/123/profile"
}
```

**GET /search?q=golang&page=2**
```json
{
    "query": "golang",
    "page": "2",
    "limit": "10",
    "results": "Search results for: golang"
}
```

**GET /api/v1/users**
```json
{
    "data": [
        {"id": 1, "name": "Alice", "email": "alice@example.com"},
        {"id": 2, "name": "Bob", "email": "bob@example.com"}
    ],
    "total": 2
}
```

## 🎯 ベストプラクティス

### 1. **RESTful 命名規則**
```go
// 良い例
GET    /users          // 複数形
GET    /users/:id      // 単数リソースは複数形パス + ID
POST   /users
PUT    /users/:id
DELETE /users/:id

// 避けるべき例
GET /getUsers
POST /createUser
GET /user/:id        // 複数形に統一すべき
```

### 2. **ルートの整理**
```go
// ルートを機能ごとにファイル分割
// routes/users.go
func RegisterUserRoutes(r *gin.RouterGroup) {
    r.GET("", listUsers)
    r.GET("/:id", getUser)
    r.POST("", createUser)
}

// main.go
api := r.Group("/api/v1")
RegisterUserRoutes(api.Group("/users"))
RegisterPostRoutes(api.Group("/posts"))
```

### 3. **バージョニング戦略**
```go
// URLパスでバージョン管理（推奨）
v1 := r.Group("/api/v1")
v2 := r.Group("/api/v2")

// ヘッダーでバージョン管理（より柔軟）
r.GET("/api/users", func(c *gin.Context) {
    version := c.GetHeader("API-Version")
    switch version {
    case "v2":
        getUsersV2(c)
    default:
        getUsersV1(c)
    }
})
```

### 4. **パラメータの検証**
```go
r.GET("/user/:id", func(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid user ID",
        })
        return
    }

    // id を使用した処理
})
```

### 5. **ルートのドキュメント化**
```go
// Swaggerコメントを使用
// @Summary ユーザー一覧取得
// @Description すべてのユーザーを取得
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {array} User
// @Router /api/v1/users [get]
r.GET("/api/v1/users", listUsers)
```

## 📊 ルーティングパフォーマンス

### ベンチマーク比較

```
BenchmarkGin_Param        20000000    70.0 ns/op    0 B/op    0 allocs/op
BenchmarkGorillaMux       500000      3100 ns/op    1280 B/op  10 allocs/op
BenchmarkHttpRouter       20000000    62.0 ns/op    0 B/op    0 allocs/op
```

Ginのルーティングは：
- ゼロアロケーション
- 極めて低いレイテンシー
- 大量のルートでもスケール

## 🐛 よくあるエラーと対処法

### 1. **ルートの重複**
```go
r.GET("/user/:id", handler1)
r.GET("/user/:name", handler2)
// panic: wildcard route ':name' conflicts with existing wildcard ':id'
```
**対処法:** パラメータ名は統一し、ハンドラー内で処理を分岐

### 2. **404 Not Found**
```go
// 定義: /user/:id
// リクエスト: /users/123  ← パスが違う
```
**対処法:** ルート定義を確認、typoに注意

### 3. **メソッドが許可されていない (405)**
```go
// 定義: r.GET("/users", handler)
// リクエスト: POST /users
// 結果: 405 Method Not Allowed
```
**対処法:** 適切なHTTPメソッドでルートを定義

### 4. **パラメータが取得できない**
```go
r.GET("/user/:id", func(c *gin.Context) {
    id := c.Query("id")  // 間違い！Query はクエリパラメータ用
    id := c.Param("id")  // 正しい
})
```

## 🔄 次のステップ

ルーティングが理解できたら、次は [Step 03: ミドルウェア](../step-03-middleware/README.md) に進みましょう。

次のステップでは以下を学びます：
- カスタムミドルウェアの作成
- 認証ミドルウェア
- ログミドルウェア
- CORS設定
- ミドルウェアチェーンの理解

## 📚 参考資料

- [Gin Routing Documentation](https://gin-gonic.com/docs/examples/routing/)
- [RESTful API Design Best Practices](https://restfulapi.net/)
- [HTTP Methods RFC](https://www.rfc-editor.org/rfc/rfc7231#section-4)

## 💡 演習問題

1. **ネストされたリソース**
   - ブログ投稿のコメント機能を実装 (`/posts/:postId/comments/:commentId`)

2. **カスタムバリデーション**
   - UUIDパラメータのバリデーションミドルウェアを作成

3. **動的ルーティング**
   - データベースから取得したルートを動的に登録

4. **ルートの一覧表示**
   - 登録されているすべてのルートを `/routes` で表示

解答例は次のステップで紹介します。
