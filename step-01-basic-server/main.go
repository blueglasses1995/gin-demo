package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Ginエンジンの作成（Logger + Recovery ミドルウェア付き）
	r := gin.Default()

	// ルートエンドポイント - ウェルカムメッセージ
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to Gin Framework!",
			"version": "1.0",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// Pingエンドポイント - 基本的な疎通確認
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// ヘルスチェックエンドポイント - サーバーの健全性確認
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"uptime": time.Now().Unix(),
		})
	})

	// サーバーの起動（ポート8080で待機）
	// r.Run() はデフォルトで :8080 を使用
	// 環境変数 PORT が設定されている場合はそれを使用
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
