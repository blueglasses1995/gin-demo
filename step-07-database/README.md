# Step 07: データベース接続（PostgreSQL + GORM）

## 📝 概要

GORMを使用してPostgreSQLデータベースに接続し、基本的なデータベース操作を実装します。

## ✅ メリット

### 1. **GORM の強力な機能**
- 自動マイグレーション
- プリロード（Eager Loading）
- トランザクション管理
- フック（Callback）機能

### 2. **型安全**
- Goの構造体でテーブルを定義
- コンパイル時の型チェック

### 3. **データベースの移植性**
- PostgreSQL、MySQL、SQLiteなど対応
- ドライバーを変更するだけで切り替え可能

## ⚠️ デメリット

- ORMのオーバーヘッド
- 複雑なクエリはRaw SQLが必要な場合がある

## 🔬 技術的原理

### 接続プール

```go
db.DB()
sqlDB, _ := db.DB()
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
sqlDB.SetConnMaxLifetime(time.Hour)
```

## 💡 ユースケース

- Webアプリケーションのデータ永続化
- APIのバックエンドストレージ

## 🚀 実装例

`main.go` と `docker-compose.yml` を参照してください。

## 🧪 動作確認

### PostgreSQLの起動
```bash
cd step-07-database
docker-compose up -d
```

### アプリケーションの起動
```bash
go mod init step-07-database
go mod tidy
go run main.go
```

### テスト
```bash
curl http://localhost:8080/users
```

## 🔄 次のステップ

[Step 08: CRUD操作](../step-08-crud/README.md)
