package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type User struct {
	ID    int    `json:"id" xml:"id"`
	Name  string `json:"name" xml:"name"`
	Email string `json:"email" xml:"email"`
}

func main() {
	r := gin.Default()

	// 1. JSON レスポンス
	r.GET("/json", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello JSON",
			"status":  "success",
			"data": gin.H{
				"id":   1,
				"name": "John",
			},
		})
	})

	// 2. 構造体をJSON化
	r.GET("/user/:id", func(c *gin.Context) {
		user := User{
			ID:    1,
			Name:  "Alice",
			Email: "alice@example.com",
		}
		c.JSON(http.StatusOK, user)
	})

	// 3. XML レスポンス
	r.GET("/xml", func(c *gin.Context) {
		user := User{ID: 1, Name: "Bob", Email: "bob@example.com"}
		c.XML(http.StatusOK, user)
	})

	// 4. YAML レスポンス
	r.GET("/yaml", func(c *gin.Context) {
		c.YAML(http.StatusOK, gin.H{
			"name":  "John",
			"email": "john@example.com",
		})
	})

	// 5. プレーンテキスト
	r.GET("/text", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, %s!", "World")
	})

	// 6. HTML レスポンス
	r.GET("/html", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, "<h1>Hello HTML</h1><p>This is a paragraph</p>")
	})

	// 7. リダイレクト
	r.GET("/redirect", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "https://google.com")
	})

	// 8. ファイルダウンロード
	r.GET("/download", func(c *gin.Context) {
		c.FileAttachment("./main.go", "downloaded-main.go")
	})

	// 9. カスタムヘッダー
	r.GET("/custom-headers", func(c *gin.Context) {
		c.Header("X-Custom-Header", "CustomValue")
		c.Header("X-Request-ID", "12345")
		c.JSON(http.StatusOK, gin.H{"message": "Check headers"})
	})

	// 10. ステータスコードのみ
	r.GET("/no-content", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	// 11. ストリーミングレスポンス
	r.GET("/stream", func(c *gin.Context) {
		c.Stream(func(w http.ResponseWriter) bool {
			c.SSEvent("message", "Hello")
			time.Sleep(time.Second)
			c.SSEvent("message", "World")
			return false // false = ストリーム終了
		})
	})

	// 12. エラーレスポンス
	r.GET("/error", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Something went wrong",
			"code":  "INTERNAL_ERROR",
		})
	})

	// 13. ページネーション付きレスポンス
	r.GET("/posts", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"data": []gin.H{
				{"id": 1, "title": "Post 1"},
				{"id": 2, "title": "Post 2"},
			},
			"pagination": gin.H{
				"current_page": 1,
				"total_pages":  10,
				"total_items":  100,
			},
		})
	})

	// 14. 条件付きレスポンス
	r.GET("/conditional", func(c *gin.Context) {
		format := c.Query("format")

		switch format {
		case "xml":
			c.XML(http.StatusOK, gin.H{"message": "XML response"})
		case "yaml":
			c.YAML(http.StatusOK, gin.H{"message": "YAML response"})
		default:
			c.JSON(http.StatusOK, gin.H{"message": "JSON response"})
		}
	})

	r.Run(":8080")
}
