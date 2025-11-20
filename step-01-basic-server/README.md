# Step 01: 基本的なHTTPサーバー

## 📝 概要

Ginフレームワークを使用して、最もシンプルなHTTPサーバーを構築します。このステップでは、Ginの基本的な使い方と、Webサーバーの起動方法を学びます。

## ✅ メリット

### 1. **シンプルな導入**
- 数行のコードでWebサーバーが起動できる
- 複雑な設定が不要
- すぐに結果が確認できる

### 2. **高いパフォーマンス**
- Ginは標準ライブラリのnet/httpをベースにしながら、最適化されたルーティングを提供
- 低レイテンシーで大量のリクエストを処理可能
- メモリ使用量が少ない

### 3. **優れた開発体験**
- ホットリロード（air等のツール使用時）
- 明確なエラーメッセージ
- 豊富なドキュメントとコミュニティサポート

### 4. **プロダクションレディ**
- デフォルトでRecoveryミドルウェアが有効（パニックからの回復）
- Loggerミドルウェアによるリクエストログ
- 本番環境でそのまま使用可能な設計

## ⚠️ デメリット

### 1. **依存関係の追加**
- 標準ライブラリのみの実装と比べて、外部パッケージへの依存が増える
- ベンダリングやバージョン管理が必要

### 2. **フレームワークの学習コスト**
- Ginの規約やAPIを学ぶ必要がある
- 標準ライブラリとは異なるアプローチ

### 3. **オーバーヘッド**
- 極めてシンプルな用途では、標準ライブラリの方が軽量な場合もある
- ただし、実用的なアプリケーションではGinの方が開発効率が高い

### 4. **柔軟性とのトレードオフ**
- フレームワークの設計思想に従う必要がある
- 完全にカスタマイズされた実装が必要な場合は制約になる可能性

## 🔬 技術的原理

### Ginエンジンの初期化

```go
r := gin.Default()
```

`gin.Default()` は以下を実行します：

1. **エンジンの作成**
   ```go
   engine := gin.New()
   ```
   - ルーターのセットアップ
   - sync.Poolの初期化（Contextの再利用用）
   - HTTPメソッドツリーの作成（GET, POST等）

2. **デフォルトミドルウェアの追加**
   ```go
   engine.Use(gin.Logger())    // リクエストログ
   engine.Use(gin.Recovery())  // パニック回復
   ```

### ルートの登録

```go
r.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{"message": "pong"})
})
```

内部動作：
1. **Radix Treeへの登録**
   - パス "/ping" がGETメソッドのツリーに追加される
   - ハンドラー関数がノードに関連付けられる

2. **ハンドラーチェーンの構築**
   ```
   [Middleware1] → [Middleware2] → [Handler]
   ```

### サーバーの起動

```go
r.Run(":8080")
```

内部で実行されること：
1. **net/http.Serverの作成**
   ```go
   &http.Server{
       Addr:    ":8080",
       Handler: engine,
   }
   ```

2. **Listenの開始**
   - TCPソケットを開く
   - ポート8080でリクエストを待機

3. **リクエスト処理ループ**
   ```
   リクエスト受信
     ↓
   新しいgoroutineで処理（並行処理）
     ↓
   ルーティング（Radix Treeで検索）
     ↓
   ミドルウェアチェーン実行
     ↓
   ハンドラー実行
     ↓
   レスポンス送信
   ```

### gin.Context の役割

各リクエストごとに `*gin.Context` が作成されます：

```go
type Context struct {
    Request   *http.Request
    Writer    ResponseWriter
    Params    Params          // URLパラメータ
    Keys      map[string]any  // ミドルウェア間でのデータ共有
    Errors    errorMsgs       // エラーの蓄積
    // ... その他のフィールド
}
```

**メモリ効率化のために sync.Pool を使用**：
- リクエスト処理後、Contextは再利用される
- GCの負荷を軽減
- メモリアロケーションを削減

## 💡 ユースケース

### 1. **ヘルスチェックエンドポイント**
```go
r.GET("/health", func(c *gin.Context) {
    c.JSON(200, gin.H{"status": "healthy"})
})
```
- Kubernetesのliveness/readiness probe
- ロードバランサーのヘルスチェック
- 監視システムのping

### 2. **シンプルなAPI**
```go
r.GET("/version", func(c *gin.Context) {
    c.JSON(200, gin.H{
        "version": "1.0.0",
        "build":   "2024-01-01",
    })
})
```
- アプリケーション情報の提供
- バージョン管理
- デバッグ情報

### 3. **ステータスページ**
```go
r.GET("/status", func(c *gin.Context) {
    c.JSON(200, gin.H{
        "server":   "running",
        "uptime":   getUptime(),
        "requests": getRequestCount(),
    })
})
```
- システム状態の監視
- メトリクス収集
- ダッシュボード表示

### 4. **マイクロサービスの基盤**
```go
r.GET("/api/v1/users", getUsersHandler)
r.POST("/api/v1/users", createUserHandler)
```
- RESTful APIの構築
- マイクロサービスアーキテクチャ
- サービス間通信

## 🚀 実装例

`main.go` を参照してください。

### 実装の詳細解説

#### 1. パッケージのインポート
```go
import (
    "github.com/gin-gonic/gin"
)
```
- Ginフレームワークのメインパッケージ
- 必要な機能がすべて含まれる

#### 2. エンジンの初期化
```go
r := gin.Default()
```
- `Default()` : Logger + Recovery ミドルウェア付き
- `New()` : ミドルウェアなしの素のエンジン（より制御が必要な場合）

#### 3. ルートハンドラーの定義
```go
r.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{
        "message": "pong",
    })
})
```
- **第1引数**: パス（"/ping"）
- **第2引数**: ハンドラー関数
- **gin.H**: `map[string]interface{}` のエイリアス
- **c.JSON()**: JSONレスポンスを送信

#### 4. 複数のエンドポイント
```go
r.GET("/", func(c *gin.Context) {
    c.JSON(200, gin.H{
        "message": "Welcome to Gin Framework!",
        "version": "1.0",
    })
})
```

#### 5. サーバーの起動
```go
r.Run(":8080")
```
- デフォルトポート8080で起動
- 環境変数 `PORT` がある場合、それを使用することも可能

### レスポンスの種類

Ginは様々なレスポンス形式をサポートします：

```go
// JSON
c.JSON(200, gin.H{"key": "value"})

// String
c.String(200, "Hello, %s", name)

// HTML
c.HTML(200, "index.html", gin.H{"title": "Main"})

// XML
c.XML(200, gin.H{"message": "xml"})

// YAML
c.YAML(200, gin.H{"message": "yaml"})

// ProtoBuf
c.ProtoBuf(200, &proto.Message{})
```

## 🧪 動作確認

### 1. サーバーの起動
```bash
cd step-01-basic-server
go mod init step-01-basic-server
go mod tidy
go run main.go
```

期待される出力：
```
[GIN-debug] [WARNING] Creating an Engine instance with the Logger and Recovery middleware already attached.

[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
 - using env:   export GIN_MODE=release
 - using code:  gin.SetMode(gin.ReleaseMode)

[GIN-debug] GET    /                         --> main.main.func1 (3 handlers)
[GIN-debug] GET    /ping                     --> main.main.func2 (3 handlers)
[GIN-debug] GET    /health                   --> main.main.func3 (3 handlers)
[GIN-debug] [WARNING] You trusted all proxies, this is NOT safe. We recommend you to set a value.
Please check https://pkg.go.dev/github.com/gin-gonic/gin#readme-don-t-trust-all-proxies for details.
[GIN-debug] Listening and serving HTTP on :8080
```

### 2. エンドポイントのテスト

#### curlを使用
```bash
# ルートエンドポイント
curl http://localhost:8080/

# Pingエンドポイント
curl http://localhost:8080/ping

# ヘルスチェック
curl http://localhost:8080/health
```

#### HTTPieを使用（より読みやすい）
```bash
http :8080/
http :8080/ping
http :8080/health
```

#### ブラウザで確認
- http://localhost:8080/
- http://localhost:8080/ping
- http://localhost:8080/health

### 3. 期待されるレスポンス

**GET /**
```json
{
    "message": "Welcome to Gin Framework!",
    "version": "1.0"
}
```

**GET /ping**
```json
{
    "message": "pong"
}
```

**GET /health**
```json
{
    "status": "healthy"
}
```

### 4. ログの確認

リクエストを送ると、以下のようなログが表示されます：
```
[GIN] 2024/01/01 - 12:00:00 | 200 |      12.345µs |       127.0.0.1 | GET      "/ping"
[GIN] 2024/01/01 - 12:00:01 | 200 |      23.456µs |       127.0.0.1 | GET      "/health"
```

## 📊 パフォーマンス測定

### ベンチマークの実行

```bash
# Apache Benchを使用
ab -n 10000 -c 100 http://localhost:8080/ping

# wrk を使用
wrk -t12 -c400 -d30s http://localhost:8080/ping
```

期待される結果：
- **スループット**: 50,000+ req/sec（マシンスペックに依存）
- **レイテンシー**: < 1ms (P99)
- **メモリ使用量**: ~10-20MB

## 🎯 ベストプラクティス

### 1. **本番環境ではgin.Defaultではなく選択的にミドルウェアを追加**
```go
r := gin.New()
r.Use(gin.Recovery())
r.Use(CustomLogger()) // カスタムロガー
```

### 2. **環境に応じたモード設定**
```go
if os.Getenv("ENV") == "production" {
    gin.SetMode(gin.ReleaseMode)
}
```

### 3. **Graceful Shutdown の実装**
```go
srv := &http.Server{
    Addr:    ":8080",
    Handler: r,
}

go func() {
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("listen: %s\n", err)
    }
}()

// シグナル待機とシャットダウン
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := srv.Shutdown(ctx); err != nil {
    log.Fatal("Server forced to shutdown:", err)
}
```

### 4. **タイムアウトの設定**
```go
srv := &http.Server{
    Addr:           ":8080",
    Handler:        r,
    ReadTimeout:    10 * time.Second,
    WriteTimeout:   10 * time.Second,
    MaxHeaderBytes: 1 << 20, // 1MB
}
```

### 5. **ヘルスチェックエンドポイントの必須化**
```go
// 本番環境では必ず実装
r.GET("/healthz", func(c *gin.Context) {
    // データベース接続チェック
    // 外部サービス接続チェック
    c.JSON(200, gin.H{"status": "ok"})
})
```

## 🐛 よくあるエラーと対処法

### 1. **ポートが既に使用されている**
```
Error: listen tcp :8080: bind: address already in use
```
**対処法**:
```bash
# 使用中のプロセスを確認
lsof -i :8080
# または
netstat -tulpn | grep :8080

# プロセスをkill
kill -9 <PID>

# または別のポートを使用
r.Run(":8081")
```

### 2. **Ginパッケージが見つからない**
```
Error: package github.com/gin-gonic/gin is not in GOROOT
```
**対処法**:
```bash
go mod init <module-name>
go get -u github.com/gin-gonic/gin
go mod tidy
```

### 3. **パーミッションエラー（ポート80/443）**
```
Error: listen tcp :80: bind: permission denied
```
**対処法**:
```bash
# sudoで実行（非推奨）
sudo go run main.go

# または高いポート番号を使用（推奨）
r.Run(":8080")

# リバースプロキシを使用（本番環境推奨）
# nginx/Caddyでポート80→8080へプロキシ
```

## 🔄 次のステップ

基本的なサーバーが起動できたら、次は [Step 02: ルーティング](../step-02-routing/README.md) に進みましょう。

次のステップでは以下を学びます：
- パスパラメータの使用
- クエリパラメータの取得
- HTTPメソッド（GET、POST、PUT、DELETE）の使い分け
- ルートグループによる整理
- RESTful API設計

## 📚 参考資料

- [Gin公式ドキュメント - Quickstart](https://gin-gonic.com/docs/quickstart/)
- [Go net/http パッケージ](https://pkg.go.dev/net/http)
- [HTTP/1.1 RFC](https://www.rfc-editor.org/rfc/rfc2616)

## 💡 演習問題

理解を深めるために、以下の演習に挑戦してみましょう：

1. **新しいエンドポイントを追加**
   - `/info` エンドポイントを作成し、サーバー起動時刻やGo バージョンを返す

2. **カスタムポートで起動**
   - 環境変数 `PORT` からポート番号を読み取る実装

3. **エラーハンドラーを追加**
   - 存在しないパスへのアクセス時に404カスタムレスポンスを返す

4. **パフォーマンス測定**
   - `ab` または `wrk` でベンチマークを実行し、結果を記録

解答例は `examples/` ディレクトリに用意されています（次回以降のステップで紹介）。
