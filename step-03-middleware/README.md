# Step 03: ミドルウェア

## 📝 概要

ミドルウェアは、HTTPリクエスト処理の前後に実行される関数です。認証、ロギング、エラーハンドリングなどの横断的関心事（Cross-Cutting Concerns）を実装します。

## ✅ メリット

### 1. **コードの再利用性**
- 共通処理を一箇所にまとめられる
- DRY原則の実現
- メンテナンスコストの削減

### 2. **関心の分離**
- ビジネスロジックと横断的処理の分離
- ハンドラーがシンプルになる
- テストが容易

### 3. **柔軟な適用範囲**
- グローバル（全ルート）
- グループ単位
- 個別ルート

### 4. **処理の順序制御**
- ミドルウェアチェーンによる明確な実行順序
- c.Next()による細かい制御
- c.Abort()による処理の中断

## ⚠️ デメリット

### 1. **パフォーマンスオーバーヘッド**
- ミドルウェアが増えるとレイテンシーが増加
- 不要なミドルウェアは削除すべき

### 2. **デバッグの複雑化**
- ミドルウェアチェーンが長いとトラブルシュートが困難
- 実行順序の理解が必要

### 3. **暗黙的な動作**
- ミドルウェアの存在が分かりにくい場合がある
- ドキュメント化が重要

## 🔬 技術的原理

### ミドルウェアチェーン

```go
type HandlerFunc func(*Context)
type HandlersChain []HandlerFunc
```

リクエスト処理フロー：
```
Request
  ↓
Middleware1 (before)
  ↓
Middleware2 (before)
  ↓
Handler
  ↓
Middleware2 (after)
  ↓
Middleware1 (after)
  ↓
Response
```

### c.Next() の動作

```go
func (c *Context) Next() {
    c.index++
    for c.index < int8(len(c.handlers)) {
        c.handlers[c.index](c)
        c.index++
    }
}
```

c.Next()を呼ぶと：
1. 次のハンドラーを実行
2. そのハンドラーが終わるまで待機
3. 制御が戻ってくる

### c.Abort() の動作

```go
func (c *Context) Abort() {
    c.index = abortIndex  // 最大値を設定
}
```

残りのハンドラーをスキップ

## 💡 ユースケース

### 1. **認証ミドルウェア**
```go
func AuthRequired() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(401, gin.H{"error": "Unauthorized"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

### 2. **ロギング**
```go
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        latency := time.Since(start)
        log.Printf("%s %s %v", c.Request.Method, c.Request.URL.Path, latency)
    }
}
```

### 3. **CORS設定**
```go
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    }
}
```

### 4. **レート制限**
```go
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
    // トークンバケットアルゴリズムの実装
}
```

## 🚀 実装例

`main.go` を参照してください。

## 🧪 動作確認

### 1. サーバー起動
```bash
cd step-03-middleware
go mod init step-03-middleware
go mod tidy
go run main.go
```

### 2. テスト

```bash
# タイミングミドルウェア
curl http://localhost:8080/

# 認証が必要なエンドポイント（失敗）
curl http://localhost:8080/admin/dashboard

# 認証成功
curl -H "Authorization: Bearer secret-token" http://localhost:8080/admin/dashboard

# レート制限テスト
for i in {1..10}; do curl http://localhost:8080/api/limited; done
```

## 🎯 ベストプラクティス

### 1. **ミドルウェアは小さく保つ**
```go
// 良い例: 単一責任
func AuthMiddleware() gin.HandlerFunc { ... }
func LoggingMiddleware() gin.HandlerFunc { ... }

// 悪い例: 複数の責任
func AuthAndLoggingMiddleware() gin.HandlerFunc { ... }
```

### 2. **エラー時は必ずAbortを呼ぶ**
```go
if err != nil {
    c.JSON(400, gin.H{"error": err.Error()})
    c.Abort()  // 重要！
    return
}
```

### 3. **グローバルミドルウェアは最小限に**
```go
// 必要なものだけグローバルに
r := gin.New()
r.Use(gin.Recovery())
r.Use(CustomLogger())

// その他はグループやルート単位で
```

### 4. **Contextへのデータ保存**
```go
// ミドルウェアで設定
c.Set("user_id", 123)

// ハンドラーで取得
userID, _ := c.Get("user_id")
```

## 🔄 次のステップ

[Step 04: リクエスト処理](../step-04-request-handling/README.md)
