# Step 04: リクエスト処理

## 📝 概要

様々な形式のリクエストデータ（JSON、Form、Query、XMLなど）を処理する方法を学びます。Ginのバインディング機能を使って、リクエストデータを Go構造体に自動マッピングします。

## ✅ メリット

### 1. **型安全なデータ処理**
- 構造体への自動マッピング
- コンパイル時の型チェック
- リファクタリングが容易

### 2. **自動バリデーション**
- バインディング時に自動検証
- 詳細なエラーメッセージ
- カスタムバリデーションのサポート

### 3. **複数フォーマットのサポート**
- JSON、XML、YAML
- Form（URL-encoded、Multipart）
- Query パラメータ
- ヘッダー

### 4. **コードの簡潔性**
- 手動パースが不要
- ボイラープレートコードの削減

## ⚠️ デメリット

### 1. **構造体定義が必要**
- 小規模なAPIでは冗長に感じる場合がある

### 2. **エラーメッセージの複雑さ**
- バリデーションエラーが技術的すぎる場合がある
- カスタムエラーメッセージが必要

### 3. **パフォーマンスオーバーヘッド**
- リフレクションを使用
- 大量の小さなリクエストでは影響がある可能性

## 🔬 技術的原理

### バインディングの種類

```go
// Must bind: エラー時に400を返す
c.Bind()
c.BindJSON()
c.BindXML()
c.BindQuery()
c.BindHeader()

// Should bind: エラー時に自分で処理
c.ShouldBind()
c.ShouldBindJSON()
c.ShouldBindQuery()
```

### 構造体タグ

```go
type User struct {
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
    Age   int    `json:"age" binding:"gte=0,lte=130"`
}
```

## 💡 ユースケース

### 1. **JSON APIリクエスト**
### 2. **フォーム送信**
### 3. **ファイルアップロード**
### 4. **クエリパラメータ**

## 🚀 実装例

`main.go` を参照してください。

## 🔄 次のステップ

[Step 05: レスポンス処理](../step-05-response-handling/README.md)
