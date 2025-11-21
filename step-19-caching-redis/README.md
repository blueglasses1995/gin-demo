# Step 19: キャッシング（Redis）

## 📝 概要

Redisを使用したキャッシング機能を実装し、アプリケーションのパフォーマンスを向上させます。

## ✅ メリット

- レスポンス速度の向上
- データベース負荷の軽減
- スケーラビリティの向上

## 🔬 キャッシュ戦略

- **Cache-Aside**: アプリケーションがキャッシュを管理
- **Write-Through**: 書き込み時にキャッシュも更新
- **Write-Behind**: 非同期でキャッシュを更新
- **TTL**: Time To Live（有効期限）

## 💡 ユースケース

- APIレスポンスのキャッシュ
- セッション管理
- レート制限
- ランキング/リーダーボード

## 🚀 実装例

`main.go` と `docker-compose.yml` を参照してください。

## 🧪 動作確認

### Redisの起動
```bash
cd step-19-caching-redis
docker-compose up -d
```

### アプリケーションの起動
```bash
go mod init step-19-caching-redis
go mod tidy
go run main.go
```

### テスト
```bash
# 最初のリクエスト（DBから取得、遅い）
curl http://localhost:8080/users/1

# 2回目のリクエスト（キャッシュから取得、速い）
curl http://localhost:8080/users/1

# キャッシュクリア
curl -X DELETE http://localhost:8080/cache/users/1
```

## 🔄 次のステップ

[Step 20: 非同期処理](../step-20-async/README.md)
