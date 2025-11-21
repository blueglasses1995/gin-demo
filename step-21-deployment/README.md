# Step 21: デプロイ

## 📝 概要

Ginアプリケーションを本番環境にデプロイする方法を学びます。無料枠がある3つのプラットフォームを紹介します。

## 🚀 デプロイオプション

### 1. Fly.io（推奨）

**特徴:**
- 無料枠あり（3つの小規模アプリ）
- グローバルエッジネットワーク
- PostgreSQL, Redis対応
- 簡単なCLI

**料金:**
- 無料: 3 shared-cpu-1x, 3GB storage
- 追加リソースは従量課金

### 2. Railway

**特徴:**
- 簡単なGitHub連携
- 自動デプロイ
- PostgreSQL, Redis, MongoDB等のプラグイン
- 使いやすいダッシュボード

**料金:**
- 無料: $5/月のクレジット
- Pro: $20/月から

### 3. Render

**特徴:**
- 無料の静的サイト/Webサービス
- 自動SSL証明書
- GitHub/GitLab連携
- PostgreSQL, Redis対応

**料金:**
- 無料: 750時間/月（スリープあり）
- Starter: $7/月から

## 📦 Fly.io へのデプロイ手順

### 1. Fly.io CLIのインストール

```bash
# macOS
brew install flyctl

# Linux
curl -L https://fly.io/install.sh | sh

# Windows
iwr https://fly.io/install.ps1 -useb | iex
```

### 2. ログイン

```bash
flyctl auth login
```

### 3. アプリケーションの初期化

```bash
cd your-gin-app
flyctl launch
```

### 4. Dockerfile の作成

`Dockerfile` を参照してください。

### 5. fly.toml の設定

`fly.toml` を参照してください。

### 6. データベースの作成

```bash
# PostgreSQL
flyctl postgres create

# Redis
flyctl redis create
```

### 7. シークレットの設定

```bash
flyctl secrets set DB_HOST=your-db-host
flyctl secrets set DB_PASSWORD=your-password
flyctl secrets set JWT_SECRET=your-secret
```

### 8. デプロイ

```bash
flyctl deploy
```

### 9. アプリケーションの確認

```bash
flyctl open
flyctl logs
flyctl status
```

## 📦 Railway へのデプロイ手順

### 1. GitHubにプッシュ

```bash
git init
git add .
git commit -m "Initial commit"
git remote add origin your-repo-url
git push -u origin main
```

### 2. Railwayでプロジェクト作成

1. https://railway.app にアクセス
2. "New Project" をクリック
3. "Deploy from GitHub repo" を選択
4. リポジトリを選択

### 3. 環境変数の設定

Railway ダッシュボードで環境変数を設定：
- `PORT=8080`
- `DB_HOST=...`
- `DB_PASSWORD=...`

### 4. PostgreSQL/Redisの追加

1. "New" をクリック
2. "Database" を選択
3. PostgreSQL または Redis を選択

### 5. 自動デプロイ

mainブランチにプッシュすると自動デプロイされます。

## 📦 Render へのデプロイ手順

### 1. render.yaml の作成

`render.yaml` を参照してください。

### 2. Renderでサービス作成

1. https://render.com にアクセス
2. "New" → "Web Service"
3. GitHubリポジトリを接続

### 3. 環境変数の設定

Render ダッシュボードで環境変数を設定。

### 4. デプロイ

自動的にビルドとデプロイが開始されます。

## 🔧 本番環境の設定

### 1. Graceful Shutdown

`main.go` を参照してください。

### 2. ヘルスチェックエンドポイント

```go
r.GET("/health", func(c *gin.Context) {
    c.JSON(200, gin.H{"status": "ok"})
})
```

### 3. 環境変数

```go
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}
```

### 4. Ginのリリースモード

```go
gin.SetMode(gin.ReleaseMode)
```

## 🔒 セキュリティチェックリスト

- [ ] 環境変数でシークレットを管理
- [ ] HTTPS/TLS の有効化
- [ ] CORS の適切な設定
- [ ] レート制限の実装
- [ ] SQLインジェクション対策
- [ ] XSS対策
- [ ] CSRF対策
- [ ] セキュリティヘッダーの設定

## 📊 監視とロギング

### Fly.io

```bash
flyctl logs
flyctl metrics
```

### Railway

ダッシュボードでログとメトリクスを確認。

### Render

ダッシュボードでログを確認。

## 🎯 パフォーマンス最適化

1. **データベース接続プール**
2. **Redisキャッシング**
3. **CDN の使用**（静的ファイル）
4. **Gzip圧縮**
5. **ページネーション**
6. **インデックスの最適化**

## 🔄 CI/CD

### GitHub Actions

`.github/workflows/deploy.yml` を参照してください。

## 💰 コスト比較

| プラットフォーム | 無料枠 | 有料プラン |
|----------|-------|--------|
| **Fly.io** | 3アプリ, 3GB | $0.0000023/秒 |
| **Railway** | $5/月クレジット | $20/月〜 |
| **Render** | 750時間/月 | $7/月〜 |

## 🎓 まとめ

おめでとうございます！これで Gin フレームワークのカリキュラムが完了しました。

学習した内容：
- ✅ Step 01-06: 基礎（ルーティング、ミドルウェア、バリデーション）
- ✅ Step 07-09: データベース（PostgreSQL、CRUD、リレーション）
- ✅ Step 10-12: セキュリティ（JWT認証、認可、CORS）
- ✅ Step 13-15: 品質（エラーハンドリング、ロギング、テスト）
- ✅ Step 16-19: 実践（設定管理、ファイルアップロード、ページネーション、Redis）
- ✅ Step 20-21: 高度（非同期処理、デプロイ）

次のステップ：
- 実際のプロジェクトを構築
- パフォーマンスチューニング
- マイクロサービスアーキテクチャの学習
- gRPC、GraphQLの学習
