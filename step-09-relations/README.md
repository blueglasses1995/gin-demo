# Step 09: リレーション処理

## 📝 概要

GORMを使用したテーブル間のリレーション（Has One, Has Many, Belongs To, Many to Many）を実装します。

## ✅ リレーションの種類

- **Has One**: 1対1（ユーザーとプロフィール）
- **Has Many**: 1対多（ユーザーと投稿）
- **Belongs To**: 所属（投稿はユーザーに属する）
- **Many to Many**: 多対多（ユーザーとロール）

## 🔬 技術的原理

### Eager Loading (Preload)
```go
db.Preload("Posts").Find(&users)
```

### Lazy Loading
```go
db.Model(&user).Association("Posts").Find(&posts)
```

## 🚀 実装例

`main.go` を参照してください。

## 🔄 次のステップ

[Step 10: 認証機能](../step-10-authentication/README.md)
