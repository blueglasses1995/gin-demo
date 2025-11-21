# Step 10: 認証機能（JWT）

## 📝 概要

JWT (JSON Web Token) を使用した認証機能を実装します。ユーザー登録、ログイン、トークンの検証を行います。

## ✅ メリット

- ステートレス認証
- スケーラブル
- モバイルアプリとの親和性が高い

## 🔬 JWT の構造

```
Header.Payload.Signature
```

- **Header**: アルゴリズム、トークンタイプ
- **Payload**: ユーザー情報、有効期限
- **Signature**: HMAC, RSA等で署名

## 🚀 実装例

`main.go` を参照してください。

## 🔄 次のステップ

[Step 11: 認可機能](../step-11-authorization/README.md)
